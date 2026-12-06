package priced

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// measurementUnits lists common physical/data units rejected after currencyless numbers.
var measurementUnits = map[string]struct{}{
	"g": {}, "kg": {}, "mg": {}, "lb": {}, "lbs": {}, "oz": {},
	"ml": {}, "l": {}, "cl": {}, "dl": {},
	"mm": {}, "cm": {}, "m": {}, "km": {}, "in": {}, "ft": {}, "yd": {}, "mi": {},
	"mph": {}, "kph": {}, "km/h": {},
	"kb": {}, "mb": {}, "gb": {}, "tb": {}, "kib": {}, "mib": {}, "gib": {},
	"px": {}, "em": {}, "rem": {}, "pt": {}, "dpi": {}, "ppi": {},
	"hz": {}, "khz": {}, "mhz": {}, "ghz": {},
	"w": {}, "kw": {}, "mw": {}, "kwh": {}, "v": {}, "mv": {}, "a": {}, "ma": {},
	"s": {}, "ms": {}, "us": {}, "ns": {}, "min": {}, "hr": {}, "hrs": {},
	"°c": {}, "°f": {}, "deg": {},
}

// quantityWords lists inventory, count, and unit words that indicate a following
// space-separated number is an unrelated quantity rather than a grouped price digit group.
var quantityWords = map[string]struct{}{
	"item": {}, "items": {}, "unit": {}, "units": {},
	"available": {}, "left": {}, "remaining": {}, "stock": {},
	"pc": {}, "pcs": {}, "piece": {}, "pieces": {},
	"pack": {}, "packs": {}, "box": {}, "boxes": {},
	"bottle": {}, "bottles": {}, "set": {}, "sets": {},
	"day": {}, "days": {}, "month": {}, "months": {},
	"year": {}, "years": {}, "hour": {}, "hours": {},
	"review": {}, "reviews": {}, "rating": {}, "ratings": {},
	"order": {}, "orders": {}, "sold": {},
	"product": {}, "products": {}, "result": {}, "results": {},
	"page": {}, "pages": {}, "ticket": {}, "tickets": {},
	"seat": {}, "seats": {}, "night": {}, "nights": {},
	"guest": {}, "guests": {}, "people": {}, "user": {}, "users": {},
	"time": {}, "times": {}, "off": {}, "qty": {}, "quantity": {},
	"state": {}, "states": {}, "country": {}, "countries": {},
}

// englishWordISOCodes lists 3-letter ISO 4217 codes that are also common
// English words in ALL-CAPS headings (e.g. "TRY 30 days", "ALL 50 states").
var englishWordISOCodes = map[string]struct{}{
	"ALL": {}, "TRY": {}, "TOP": {}, "CUP": {}, "PEN": {}, "BOB": {},
	"RON": {}, "SOS": {}, "MAD": {}, "GEL": {}, "BAM": {}, "BTN": {},
}

func scanText(text string, ro resolvedOptions) (ExtractResult, error) {
	if len(text) > ro.limits.MaxInputBytes {
		return ExtractResult{}, &LimitError{
			Resource: "input_bytes",
			Limit:    ro.limits.MaxInputBytes,
			Actual:   len(text),
		}
	}
	if !utf8.ValidString(text) {
		return ExtractResult{}, ErrInvalidUTF8
	}

	var (
		prices                 []Price
		diagnostics            []Diagnostic
		candidates             int
		hasMalformedMonetary   bool
		hasConflictingCurrency bool
	)

	addDiag := func(code string, start, end int, msg string) {
		if len(diagnostics) < ro.limits.MaxDiagnostics {
			diagnostics = append(diagnostics, Diagnostic{
				Code:    code,
				Span:    Span{Start: start, End: end},
				Message: msg,
			})
		}
	}

	n := len(text)
	i := 0
	for i < n {
		// Skip URLs cleanly so embedded numbers/symbols are ignored.
		if end, ok := skipURLOrEmail(text, i); ok {
			i = end
			continue
		}

		// Optional accounting open parenthesis.
		acctParen := false
		exprStart := i
		pos := i
		if ro.allowAccountingParen && text[pos] == '(' {
			acctParen = true
			pos++
			pos = skipInlineSpaces(text, pos)
		}

		// Optional leading sign before currency or number (e.g. "-$12.50", "+£20", "-12.50").
		signNeg := false
		signPos := -1
		if pos < n {
			r, w := utf8.DecodeRuneInString(text[pos:])
			if (isMinusRune(r) || isPlusRune(r)) && validUnarySignLeft(text, pos, acctParen) {
				nextPos := pos + w
				if nextPos < n {
					nr, _ := utf8.DecodeRuneInString(text[nextPos:])
					_, _, isDig := decodeDigit(nr)
					_, isCur := matchCurrencyAt(text, nextPos, ro.limits.MaxCurrencyLen)
					isLeadDot := (nr == '.' || nr == ',') && hasDigitAfter(text, nextPos)
					if isDig || isCur || isLeadDot {
						signNeg = isMinusRune(r)
						signPos = pos
						pos = nextPos
					}
				}
			}
		}

		// Try prefix currency match.
		var prefixCur currencyMatch
		hasPrefixCur := false
		prefixConflict := false
		if pos < n {
			if m, ok := matchCurrencyAt(text, pos, ro.limits.MaxCurrencyLen); ok {
				prefixCur = m
				hasPrefixCur = true
				pos = m.end

				// Check for a second adjacent currency token before the number
				// (e.g. compatible "USD $100" vs contradictory "EUR $100").
				afterFirst := skipInlineSpaces(text, pos)
				if m2, ok2 := matchCurrencyAt(text, afterFirst, ro.limits.MaxCurrencyLen); ok2 {
					if prefixCur.def.isISOCode && !m2.def.isISOCode && slices.Contains(m2.def.codes, prefixCur.def.codes[0]) {
						prefixCur.end = m2.end
						prefixCur.raw = text[prefixCur.start:m2.end]
						pos = m2.end
					} else if !prefixCur.def.isISOCode && m2.def.isISOCode && slices.Contains(prefixCur.def.codes, m2.def.codes[0]) {
						prefixCur.def = m2.def
						prefixCur.end = m2.end
						prefixCur.raw = text[prefixCur.start:m2.end]
						pos = m2.end
					} else if !currenciesCompatible(prefixCur.def.codes, m2.def.codes) {
						// Contradictory adjacent prefix currencies (e.g. "EUR $100").
						prefixConflict = true
						pos = m2.end
					}
				}

				pos = skipInlineSpaces(text, pos)

				// Optional sign between currency and amount (e.g. "$-12.50", "EUR -45.00").
				if signPos < 0 && pos < n {
					r, w := utf8.DecodeRuneInString(text[pos:])
					if isMinusRune(r) || isPlusRune(r) {
						nextPos := pos + w
						if nextPos < n {
							nr, _ := utf8.DecodeRuneInString(text[nextPos:])
							_, _, isDig := decodeDigit(nr)
							isLeadDot := (nr == '.' || nr == ',') && hasDigitAfter(text, nextPos)
							if isDig || isLeadDot {
								signNeg = isMinusRune(r)
								signPos = pos
								pos = nextPos
							}
						}
					}
				}
			}
		}

		// Try scanning a numeric token at pos.
		if pos < n {
			numStart := pos
			numEnd, okNum := scanNumberToken(text, numStart, ro.limits.MaxDigits, hasPrefixCur, ro.limits.MaxCurrencyLen)
			if okNum {
				candidates++
				if candidates > ro.limits.MaxCandidates {
					return ExtractResult{}, &LimitError{
						Resource: "candidates",
						Limit:    ro.limits.MaxCandidates,
						Actual:   candidates,
					}
				}

				if prefixConflict {
					hasConflictingCurrency = true
					addDiag("conflicting_currency", prefixCur.start, numEnd, "contradictory currency markers adjacent to amount")
					i = advancePastToken(text, i, numEnd)
					continue
				}

				// Check for Euro infix decimal form (e.g. "1,235€99" or "35€ 99") when no prefix currency.
				infixEuro := false
				var infixCurSpan Span
				var infixFrac string
				afterNum := numEnd
				if !hasPrefixCur {
					if frac, curSp, newEnd, okInfix := matchEuroInfix(text, numEnd, ro.limits.MaxCurrencyLen); okInfix {
						infixEuro = true
						infixCurSpan = curSp
						infixFrac = frac
						afterNum = newEnd
					}
				}

				// Check for non-price boundaries around the numeric span (dates, timestamps, %, scientific, alphanumeric IDs).
				if isRejectedNumericContext(text, numStart, afterNum, hasPrefixCur || infixEuro, ro.limits.MaxCurrencyLen) {
					addDiag("rejected_context", numStart, afterNum, "numeric token in non-price context")
					i = advancePastToken(text, i, afterNum)
					continue
				}

				// Check for suffix currency token (if not infixEuro).
				var suffixCur currencyMatch
				hasSuffixCur := false
				exprEnd := afterNum
				if !infixEuro {
					curPos := skipInlineSpaces(text, afterNum)
					if m, ok := matchCurrencyAt(text, curPos, ro.limits.MaxCurrencyLen); ok {
						if !hasPrefixCur {
							if !isCurrencyPrefixForNextNumber(text, afterNum, m.start, m.end, ro.limits.MaxDigits, ro.limits.MaxCurrencyLen) {
								suffixCur = m
								hasSuffixCur = true
								exprEnd = m.end
							}
						} else if !isCurrencyPrefixForNextNumber(text, afterNum, m.start, m.end, ro.limits.MaxDigits, ro.limits.MaxCurrencyLen) {
							// Both prefix and suffix currency markers are adjacent to this amount.
							if currenciesCompatible(prefixCur.def.codes, m.def.codes) {
								if len(prefixCur.def.codes) > 1 && m.def.isISOCode {
									suffixCur = m
									hasSuffixCur = true
									exprEnd = m.end
								} else if prefixCur.def.isISOCode && m.def.isISOCode && prefixCur.def.codes[0] == m.def.codes[0] {
									suffixCur = m
									hasSuffixCur = true
									exprEnd = m.end
								}
							} else {
								// Contradictory prefix + suffix currencies (e.g. "$100 EUR", "€100 USD", "USD 100 CAD").
								hasConflictingCurrency = true
								addDiag("conflicting_currency", prefixCur.start, m.end, "contradictory prefix and suffix currency markers")
								i = advancePastToken(text, i, m.end)
								continue
							}
						}
					}
				}

				// Handle accounting closing parenthesis.
				if acctParen {
					closePos := skipInlineSpaces(text, exprEnd)
					if closePos < n && text[closePos] == ')' {
						exprEnd = closePos + 1
						signNeg = true
					} else {
						acctParen = false
						exprStart = computeExprStart(numStart, signPos, hasPrefixCur, prefixCur.start)
					}
				} else {
					exprStart = computeExprStart(numStart, signPos, hasPrefixCur, prefixCur.start)
				}

				// Guard against ALL-CAPS English words colliding with ISO codes before quantities
				// (e.g. "TRY 30 days free", "ALL 50 states").
				if hasPrefixCur && !hasSuffixCur && prefixCur.def.isISOCode {
					if _, isEng := englishWordISOCodes[prefixCur.raw]; isEng && isFollowedByQuantityOrUnit(text, afterNum) {
						addDiag("rejected_context", prefixCur.start, afterNum, "ISO code colliding with English word before quantity")
						i = advancePastToken(text, i, afterNum)
						continue
					}
				}

				hasAnyCurrency := hasPrefixCur || hasSuffixCur || infixEuro

				if !hasAnyCurrency && !ro.allowCurrencyless {
					i = advancePastToken(text, i, afterNum)
					continue
				}

				if !hasAnyCurrency {
					if phoneEnd, isPhone := matchPhoneNumberEnd(text, exprStart, afterNum, signPos >= 0); isPhone {
						addDiag("rejected_non_price", exprStart, phoneEnd, "currencyless phone number rejected")
						i = advancePastToken(text, i, phoneEnd)
						continue
					}
					if isFollowedByMeasurementUnit(text, afterNum) {
						addDiag("rejected_non_price", exprStart, afterNum, "currencyless number followed by measurement unit")
						i = advancePastToken(text, i, afterNum)
						continue
					}
				}

				// Interpret numeric value.
				var pn parsedNumber
				var err error
				if infixEuro {
					pn, err = interpretEuroInfix(text[numStart:numEnd], infixFrac, signNeg, ro.numCfg)
				} else {
					pn, err = interpretNumber(text[numStart:numEnd], signNeg, ro.numCfg)
				}
				if err != nil {
					if _, isLim := err.(*LimitError); isLim {
						return ExtractResult{}, err
					}
					if hasAnyCurrency {
						hasMalformedMonetary = true
					}
					addDiag("malformed_number", numStart, afterNum, "malformed numeric format")
					i = advancePastToken(text, i, afterNum)
					continue
				}

				// Resolve currency metadata.
				var (
					rawCur    string
					curSpan   Span
					curCode   string
					curAmbig  bool
					curHinted bool
					curCands  []string
					activeDef *currencySymbolDef
				)
				switch {
				case infixEuro:
					rawCur = "€"
					curSpan = infixCurSpan
					activeDef = currencyByToken["€"]
					curCode, curAmbig, curCands, err = resolveCurrencyWithContext(activeDef, ro.hintCode, ro.hintCandidates, ro.localeCurrency)
					if err != nil {
						return ExtractResult{}, err
					}
				case hasPrefixCur && hasSuffixCur:
					rawCur = suffixCur.raw
					curSpan = Span{Start: suffixCur.start, End: suffixCur.end}
					activeDef = suffixCur.def
					curCode, curAmbig, curCands, err = resolveCurrencyWithContext(activeDef, ro.hintCode, ro.hintCandidates, ro.localeCurrency)
					if err != nil {
						return ExtractResult{}, err
					}
				case hasPrefixCur:
					rawCur = prefixCur.raw
					curSpan = Span{Start: prefixCur.start, End: prefixCur.end}
					activeDef = prefixCur.def
					curCode, curAmbig, curCands, err = resolveCurrencyWithContext(activeDef, ro.hintCode, ro.hintCandidates, ro.localeCurrency)
					if err != nil {
						return ExtractResult{}, err
					}
				case hasSuffixCur:
					rawCur = suffixCur.raw
					curSpan = Span{Start: suffixCur.start, End: suffixCur.end}
					activeDef = suffixCur.def
					curCode, curAmbig, curCands, err = resolveCurrencyWithContext(activeDef, ro.hintCode, ro.hintCandidates, ro.localeCurrency)
					if err != nil {
						return ExtractResult{}, err
					}
				default:
					// Currencyless: never populate observed Currency with a hint absent from source.
					if ro.hintCode != "" {
						curCode = ro.hintCode
						curHinted = true
						curCands = []string{ro.hintCode}
					} else if len(ro.hintCandidates) > 0 {
						curHinted = true
						curAmbig = len(ro.hintCandidates) > 1
						curCands = slices.Clone(ro.hintCandidates)
					}
				}

				if len(prices) >= ro.limits.MaxResults {
					return ExtractResult{}, &LimitError{
						Resource: "results",
						Limit:    ro.limits.MaxResults,
						Actual:   len(prices) + 1,
					}
				}

				if pn.ambiguous {
					addDiag("ambiguous_amount", numStart, afterNum, "multiple numeric interpretations are plausible")
				}
				if curAmbig {
					addDiag("ambiguous_currency", curSpan.Start, curSpan.End, "currency symbol maps to multiple ISO 4217 codes")
				}

				isNeg := signNeg
				if pn.amount.IsSet() {
					isNeg = pn.amount.IsNegative()
				}

				prices = append(prices, Price{
					Amount:              pn.amount,
					AmountText:          text[numStart:afterNum],
					Currency:            rawCur,
					CurrencyCode:        curCode,
					CurrencyAmbiguous:   curAmbig,
					CurrencyFromHint:    curHinted,
					CandidateCurrencies: curCands,
					NumericAmbiguous:    pn.ambiguous,
					Interpretations:     pn.interpretations,
					Negative:            isNeg,
					Raw:                 text[exprStart:exprEnd],
					Start:               exprStart,
					End:                 exprEnd,
					AmountSpan:          Span{Start: numStart, End: afterNum},
					CurrencySpan:        curSpan,
				})

				i = exprEnd
				continue
			}
		}

		_, w := utf8.DecodeRuneInString(text[i:])
		if w <= 0 {
			w = 1
		}
		i += w
	}

	return ExtractResult{
		Prices:                 prices,
		Diagnostics:            diagnostics,
		hasMalformedMonetary:   hasMalformedMonetary,
		hasConflictingCurrency: hasConflictingCurrency,
	}, nil
}

const maxInlineSpaceRunes = 8

func skipInlineSpaces(text string, pos int) int {
	count := 0
	for pos < len(text) && count < maxInlineSpaceRunes {
		r, w := utf8.DecodeRuneInString(text[pos:])
		if !isInlineSpace(r) {
			break
		}
		pos += w
		count++
	}
	return pos
}

func advancePastToken(text string, cur, tokenEnd int) int {
	if tokenEnd > cur {
		return tokenEnd
	}
	_, w := utf8.DecodeRuneInString(text[cur:])
	if w <= 0 {
		return cur + 1
	}
	return cur + w
}

func validUnarySignLeft(text string, pos int, acctParen bool) bool {
	if acctParen || pos == 0 {
		return true
	}
	prev, _ := utf8.DecodeLastRuneInString(text[:pos])
	if unicode.IsLetter(prev) || unicode.IsDigit(prev) || prev == ')' || prev == ']' {
		return false
	}
	return true
}

func hasDigitAfter(text string, pos int) bool {
	_, w := utf8.DecodeRuneInString(text[pos:])
	if pos+w >= len(text) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[pos+w:])
	_, _, ok := decodeDigit(r)
	return ok
}

// scanNumberToken greedily scans a candidate numeric token starting at pos.
// Consecutive internal non-space separators followed by digits (e.g. "1,,234",
// "12..50") are consumed so interpretNumber rejects the malformed expression
// rather than truncating it. Legitimate trailing punctuation ("$10.") stops
// cleanly before the punctuation.
func scanNumberToken(text string, pos int, maxDigits int, hasPrefixCur bool, maxCurLen int) (int, bool) {
	n := len(text)
	if pos >= n {
		return pos, false
	}

	r, w := utf8.DecodeRuneInString(text[pos:])
	_, script, isDig := decodeDigit(r)
	cur := pos
	digits := 0

	if isDig {
		digits = 1
		cur += w
	} else if (r == '.' || r == ',') && pos+w < n {
		if pos > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:pos])
			if unicode.IsLetter(prev) || unicode.IsDigit(prev) {
				return pos, false
			}
		}
		nr, nw := utf8.DecodeRuneInString(text[pos+w:])
		_, sc, ok := decodeDigit(nr)
		if !ok {
			return pos, false
		}
		script = sc
		digits = 1
		cur = pos + w + nw
	} else {
		return pos, false
	}

	for cur < n {
		r, w := utf8.DecodeRuneInString(text[cur:])
		if _, _, ok := decodeDigit(r); ok {
			cur += w
			digits++
			if maxDigits > 0 && digits > maxDigits {
				// Consume remaining contiguous digits so interpretNumber reports LimitError cleanly.
				for cur < n {
					rr, ww := utf8.DecodeRuneInString(text[cur:])
					if _, _, ok2 := decodeDigit(rr); !ok2 {
						break
					}
					cur += ww
				}
				return cur, true
			}
			continue
		}

		sk := classifySep(r)
		if sk == sepNone {
			break
		}

		if sk == sepSpace {
			// Only consume space as internal grouping separator if followed by
			// exactly 3 digits of the same script, AND not followed by a quantity/unit/percent
			// word (or another currency when already currency-prefixed).
			nextPos := cur + w
			cnt, end3 := countScriptDigits(text, nextPos, script, 4)
			if cnt == 3 {
				if r == ' ' && shouldNotMergeSpaceGroup(text, end3, hasPrefixCur, maxCurLen) {
					break
				}
				cur = end3
				digits += 3
				if maxDigits > 0 && digits > maxDigits {
					return cur, true
				}
				continue
			}
			break
		}

		// Non-space separator (., ,, ٫, ٬, ', ’): look past any consecutive non-space
		// separators; if followed by a digit, consume them so malformed sequences like
		// "$1,,234" or "$12..50" are rejected cleanly instead of truncated.
		sepEnd := cur + w
		for sepEnd < n {
			sr, sw := utf8.DecodeRuneInString(text[sepEnd:])
			ssk := classifySep(sr)
			if ssk == sepNone || ssk == sepSpace {
				break
			}
			sepEnd += sw
		}
		if sepEnd < n {
			nr, _ := utf8.DecodeRuneInString(text[sepEnd:])
			if _, _, ok := decodeDigit(nr); ok {
				cur = sepEnd
				continue
			}
		}
		break
	}

	return cur, digits > 0
}

func shouldNotMergeSpaceGroup(text string, after3 int, hasPrefixCur bool, maxCurLen int) bool {
	if after3 >= len(text) {
		return false
	}
	// If followed immediately by '.' or ',' + digits (e.g. "1 234,56" or "5 833,00"),
	// it is a grouped decimal number, not an unrelated integer quantity.
	r, _ := utf8.DecodeRuneInString(text[after3:])
	if (r == '.' || r == ',' || r == '\u066B') && hasDigitAfter(text, after3) {
		return false
	}
	// Reject merging if followed by '%', quantity word, or measurement unit.
	sp := skipInlineSpaces(text, after3)
	if sp < len(text) {
		sr, _ := utf8.DecodeRuneInString(text[sp:])
		if sr == '%' || sr == '\uFF05' {
			return true
		}
		// Check currency first (e.g. "1 250 000 Ft" where "Ft" is HUF, not feet "ft").
		if _, isCur := matchCurrencyAt(text, sp, maxCurLen); isCur {
			// If already currency-prefixed (e.g. "$10 100 €"), do not absorb 100 into $10.
			return hasPrefixCur
		}
		if isFollowedByQuantityOrUnit(text, after3) {
			return true
		}
	}
	return false
}

func countScriptDigits(text string, pos int, wantScript digitScript, limit int) (int, int) {
	cnt := 0
	cur := pos
	for cur < len(text) && cnt < limit {
		r, w := utf8.DecodeRuneInString(text[cur:])
		_, sc, ok := decodeDigit(r)
		if !ok || (wantScript != scriptNone && sc != wantScript) {
			break
		}
		cnt++
		cur += w
	}
	return cnt, cur
}

func matchEuroInfix(text string, numEnd int, maxCurLen int) (frac string, curSpan Span, newEnd int, ok bool) {
	curPos := skipInlineSpaces(text, numEnd)
	if curPos >= len(text) || !strings.HasPrefix(text[curPos:], "€") {
		return "", Span{}, numEnd, false
	}
	euroLen := len("€")
	afterEuro := skipInlineSpaces(text, curPos+euroLen)
	cnt, end2 := countScriptDigits(text, afterEuro, scriptASCII, 3)
	if cnt != 2 {
		return "", Span{}, numEnd, false
	}
	afterFrac := skipInlineSpaces(text, end2)
	if afterFrac < len(text) {
		r, _ := utf8.DecodeRuneInString(text[afterFrac:])
		if r == '%' || r == '\uFF05' {
			return "", Span{}, numEnd, false
		}
		if _, hasNextCur := matchCurrencyAt(text, afterFrac, maxCurLen); hasNextCur {
			return "", Span{}, numEnd, false
		}
		if isFollowedByQuantityOrUnit(text, end2) {
			return "", Span{}, numEnd, false
		}
	}
	if end2 < len(text) {
		r, _ := utf8.DecodeRuneInString(text[end2:])
		if unicode.IsLetter(r) || r == '.' || r == ',' {
			return "", Span{}, numEnd, false
		}
	}
	return text[afterEuro:end2], Span{Start: curPos, End: curPos + euroLen}, end2, true
}

func interpretEuroInfix(intRaw, frac string, neg bool, cfg numberConfig) (parsedNumber, error) {
	if cfg.strict && cfg.decSep != sepNone {
		return parsedNumber{}, ErrMalformedNumber
	}
	pn, err := interpretNumber(intRaw, false, numberConfig{
		decSep:    sepNone,
		grpSep:    cfg.grpSep,
		strict:    cfg.strict,
		heuristic: HeuristicGroupThree,
		maxDigits: cfg.maxDigits,
		maxScale:  cfg.maxScale,
	})
	if err != nil {
		return parsedNumber{}, err
	}
	if pn.ambiguous || pn.amount.Scale() != 0 {
		return parsedNumber{}, ErrMalformedNumber
	}
	totalDigits := len(pn.amount.IntegerPart()) + len(frac)
	if cfg.maxDigits > 0 && totalDigits > cfg.maxDigits {
		return parsedNumber{}, &LimitError{Resource: "digits", Limit: cfg.maxDigits, Actual: totalDigits}
	}
	if cfg.maxScale > 0 && len(frac) > cfg.maxScale {
		return parsedNumber{}, &LimitError{Resource: "scale", Limit: cfg.maxScale, Actual: len(frac)}
	}
	return parsedNumber{amount: newAmountNormalized(neg, pn.amount.IntegerPart(), frac)}, nil
}

func computeExprStart(numStart, signPos int, hasPrefixCur bool, prefixStart int) int {
	start := numStart
	if signPos >= 0 && signPos < start {
		start = signPos
	}
	if hasPrefixCur && prefixStart < start {
		start = prefixStart
	}
	return start
}

func isCurrencyPrefixForNextNumber(text string, numEnd, curStart, curEnd, maxDigits, maxCurLen int) bool {
	pos := skipInlineSpaces(text, curEnd)
	if pos >= len(text) {
		return false
	}
	r, w := utf8.DecodeRuneInString(text[pos:])
	if isMinusRune(r) || isPlusRune(r) {
		pos += w
		if pos >= len(text) {
			return false
		}
		r, _ = utf8.DecodeRuneInString(text[pos:])
	}
	_, _, isDig := decodeDigit(r)
	if !isDig {
		return false
	}
	if curStart > numEnd && pos == curEnd {
		return true
	}
	if nextNumEnd, ok := scanNumberToken(text, pos, maxDigits, true, maxCurLen); ok {
		if isRejectedNumericContext(text, pos, nextNumEnd, true, maxCurLen) {
			return false
		}
		afterNext := skipInlineSpaces(text, nextNumEnd)
		if _, hasOwnSuffix := matchCurrencyAt(text, afterNext, maxCurLen); hasOwnSuffix {
			return false
		}
		if isFollowedByQuantityOrUnit(text, nextNumEnd) {
			return false
		}
	}
	return true
}

func isRejectedNumericContext(text string, start, end int, hasCurrency bool, maxCurLen int) bool {
	if start > 0 {
		prev, _ := utf8.DecodeLastRuneInString(text[:start])
		if !hasCurrency && (unicode.IsLetter(prev) || prev == '_') {
			return true
		}
		if prev == ':' || prev == '/' {
			return true
		}
		if prev == '-' && !hasCurrency {
			if start >= 2 {
				pp, _ := utf8.DecodeLastRuneInString(text[:start-1])
				if unicode.IsDigit(pp) || unicode.IsLetter(pp) {
					return true
				}
			}
		}
	}

	if end < len(text) {
		next, w := utf8.DecodeRuneInString(text[end:])
		if next == '%' || next == '\uFF05' {
			return true
		}
		if (next == 'e' || next == 'E') && end+w < len(text) {
			nr, nw := utf8.DecodeRuneInString(text[end+w:])
			if nr == '+' || nr == '-' {
				if end+w+nw < len(text) {
					nnr, _ := utf8.DecodeRuneInString(text[end+w+nw:])
					if _, _, isDig := decodeDigit(nnr); isDig {
						return true
					}
				}
			} else if _, _, isDig := decodeDigit(nr); isDig {
				return true
			}
		}
		if next == ':' {
			return true
		}
		if next == '/' && !hasCurrency {
			if end+w < len(text) {
				nr, _ := utf8.DecodeRuneInString(text[end+w:])
				if _, _, isDig := decodeDigit(nr); isDig {
					return true
				}
			}
		}
		if next == '-' && !hasCurrency {
			if end+w < len(text) {
				nr, _ := utf8.DecodeRuneInString(text[end+w:])
				if _, _, isDig := decodeDigit(nr); isDig {
					return true
				}
			}
		}
		if unicode.IsLetter(next) || next == '_' {
			if _, ok := matchCurrencyAt(text, end, maxCurLen); !ok {
				if !(hasCurrency && isEastAsianScript(next)) {
					return true
				}
			}
		}
	}

	sp := skipInlineSpaces(text, end)
	if sp < len(text) && (text[sp] == '%' || strings.HasPrefix(text[sp:], "\uFF05")) {
		return true
	}

	return false
}

func isFollowedByMeasurementUnit(text string, end int) bool {
	word, ok := nextWordToken(text, end)
	if !ok {
		return false
	}
	_, isUnit := measurementUnits[word]
	return isUnit
}

// proseCollidingUnits lists short measurement abbreviations that also appear as
// high-frequency prose words (e.g., "€10 000 in cash", "€10 000 a year").
// These are never treated as trailing measurement units when deciding whether
// to keep a space-grouped 3-digit price group intact.
var proseCollidingUnits = map[string]struct{}{
	"a": {}, "in": {}, "us": {}, "em": {}, "mi": {}, "ma": {}, "v": {}, "s": {}, "l": {},
}

func isFollowedByQuantityOrUnit(text string, end int) bool {
	word, ok := nextWordToken(text, end)
	if !ok {
		return false
	}
	if _, isQty := quantityWords[word]; isQty {
		return true
	}
	if _, collides := proseCollidingUnits[word]; collides {
		return false
	}
	_, isUnit := measurementUnits[word]
	return isUnit
}

func nextWordToken(text string, end int) (string, bool) {
	pos := skipInlineSpaces(text, end)
	if pos >= len(text) {
		return "", false
	}
	uEnd := pos
	for uEnd < len(text) {
		r, w := utf8.DecodeRuneInString(text[uEnd:])
		if unicode.IsLetter(r) || r == '°' || r == '/' {
			uEnd += w
			continue
		}
		break
	}
	if uEnd == pos {
		return "", false
	}
	return strings.ToLower(text[pos:uEnd]), true
}

func matchPhoneNumberEnd(text string, start, end int, hasSign bool) (int, bool) {
	if !hasSign || start >= len(text) || text[start] != '+' {
		return end, false
	}
	cur := end
	groups := 0
	for cur < len(text) {
		pos := skipInlineSpaces(text, cur)
		if pos < len(text) && text[pos] == '-' {
			pos++
		}
		if pos == cur || pos >= len(text) {
			break
		}
		r, _ := utf8.DecodeRuneInString(text[pos:])
		if _, _, isDig := decodeDigit(r); !isDig {
			break
		}
		for pos < len(text) {
			rr, ww := utf8.DecodeRuneInString(text[pos:])
			if _, _, ok := decodeDigit(rr); !ok {
				break
			}
			pos += ww
		}
		cur = pos
		groups++
	}
	if groups > 0 {
		return cur, true
	}
	return end, false
}

func skipURLOrEmail(text string, pos int) (int, bool) {
	rem := text[pos:]
	if strings.HasPrefix(rem, "http://") || strings.HasPrefix(rem, "https://") || strings.HasPrefix(rem, "ftp://") || strings.HasPrefix(rem, "www.") {
		if pos > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:pos])
			if unicode.IsLetter(prev) || unicode.IsDigit(prev) {
				return pos, false
			}
		}
		end := pos
		for end < len(text) {
			r, w := utf8.DecodeRuneInString(text[end:])
			if unicode.IsSpace(r) || r == ')' || r == ']' || r == '>' || r == '"' || r == '\'' {
				break
			}
			end += w
		}
		return end, true
	}
	return pos, false
}

func isEastAsianScript(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}
