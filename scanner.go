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
		prices      []Price
		diagnostics []Diagnostic
		candidates  int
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
		// Skip URLs and email addresses cleanly so embedded numbers/symbols are ignored.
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
				// Sign must be immediately followed (no whitespace) by a currency or digit/leading-dot.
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
		if pos < n {
			if m, ok := matchCurrencyAt(text, pos, ro.limits.MaxCurrencyLen); ok {
				prefixCur = m
				hasPrefixCur = true
				pos = m.end

				// Handle combo prefix like "USD $100" or "CAD$50".
				if prefixCur.def.isISOCode {
					afterISO := skipInlineSpaces(text, pos)
					if m2, ok2 := matchCurrencyAt(text, afterISO, ro.limits.MaxCurrencyLen); ok2 && !m2.def.isISOCode {
						if slices.Contains(m2.def.codes, prefixCur.def.codes[0]) {
							// Combine span to include both ISO code and symbol, preserving ISO code resolution.
							prefixCur.end = m2.end
							prefixCur.raw = text[prefixCur.start:m2.end]
							pos = m2.end
						}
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
			numEnd, okNum := scanNumberToken(text, numStart, ro.limits.MaxDigits)
			if okNum {
				candidates++
				if candidates > ro.limits.MaxCandidates {
					return ExtractResult{}, &LimitError{
						Resource: "candidates",
						Limit:    ro.limits.MaxCandidates,
						Actual:   candidates,
					}
				}

				// Check for Euro infix decimal form (e.g. "1,235€99" or "35€ 99") when no prefix currency.
				infixEuro := false
				var infixCurSpan Span
				var infixFrac string
				afterNum := numEnd
				if !hasPrefixCur {
					if frac, curSp, newEnd, okInfix := matchEuroInfix(text, numEnd); okInfix {
						infixEuro = true
						infixCurSpan = curSp
						infixFrac = frac
						afterNum = newEnd
					}
				}

				// Check for non-price boundaries around the numeric span (dates, timestamps, %, scientific, alphanumeric IDs).
				if isRejectedNumericContext(text, numStart, afterNum, hasPrefixCur || infixEuro) {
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
						// Only attach suffix currency if either there is no prefix currency,
						// OR prefix is an ambiguous symbol and suffix is a compatible ISO code (e.g. "$100 USD").
						if !hasPrefixCur {
							// Guard: if suffix currency is immediately followed by another number (e.g. "€10 €20" or "2 $50"),
							// prefer attaching the currency as prefix to the NEXT number unless there's no number after it.
							if !isCurrencyPrefixForNextNumber(text, afterNum, m.start, m.end, ro.limits.MaxCurrencyLen) {
								suffixCur = m
								hasSuffixCur = true
								exprEnd = m.end
							}
						} else if len(prefixCur.def.codes) > 1 && m.def.isISOCode && slices.Contains(prefixCur.def.codes, m.def.codes[0]) {
							suffixCur = m
							hasSuffixCur = true
							exprEnd = m.end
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
						// Unclosed parenthesis: not an accounting parenthesized expression.
						acctParen = false
						exprStart = computeExprStart(numStart, signPos, hasPrefixCur, prefixCur.start)
					}
				} else {
					exprStart = computeExprStart(numStart, signPos, hasPrefixCur, prefixCur.start)
				}

				hasAnyCurrency := hasPrefixCur || hasSuffixCur || infixEuro

				// If currencyless and not allowed, skip (unless standalone parse handles it).
				if !hasAnyCurrency && !ro.allowCurrencyless {
					i = advancePastToken(text, i, afterNum)
					continue
				}

				// For currencyless numbers, reject phone-like or measurement-unit contexts.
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
					// Parse integer part (before €) with grouping validation, then attach 2-digit fraction.
					pn, err = interpretEuroInfix(text[numStart:numEnd], infixFrac, signNeg, ro.numCfg)
				} else {
					pn, err = interpretNumber(text[numStart:numEnd], signNeg, ro.numCfg)
				}
				if err != nil {
					if _, isLim := err.(*LimitError); isLim {
						return ExtractResult{}, err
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
					curCands  []string
					activeDef *currencySymbolDef
				)
				switch {
				case infixEuro:
					rawCur = "€"
					curSpan = infixCurSpan
					curCode = "EUR"
					curAmbig = false
					curCands = []string{"EUR"}
				case hasPrefixCur && hasSuffixCur:
					// Combo like "$100 USD": suffix ISO code disambiguates prefix symbol.
					rawCur = suffixCur.raw
					curSpan = Span{Start: suffixCur.start, End: suffixCur.end}
					curCode = suffixCur.def.codes[0]
					curAmbig = false
					curCands = []string{curCode}
				case hasPrefixCur:
					rawCur = prefixCur.raw
					curSpan = Span{Start: prefixCur.start, End: prefixCur.end}
					activeDef = prefixCur.def
					curCode, curAmbig, curCands = resolveCurrencyWithContext(activeDef, ro.hintCode, ro.localeCurrency)
				case hasSuffixCur:
					rawCur = suffixCur.raw
					curSpan = Span{Start: suffixCur.start, End: suffixCur.end}
					activeDef = suffixCur.def
					curCode, curAmbig, curCands = resolveCurrencyWithContext(activeDef, ro.hintCode, ro.localeCurrency)
				default:
					// Currencyless: apply CurrencyHint if provided.
					if ro.hintCode != "" {
						curCode = ro.hintCode
						curCands = []string{ro.hintCode}
					} else if ro.hintRaw != "" {
						rawCur = ro.hintRaw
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

		// Advance by one UTF-8 rune.
		_, w := utf8.DecodeRuneInString(text[i:])
		if w <= 0 {
			w = 1
		}
		i += w
	}

	return ExtractResult{
		Prices:      prices,
		Diagnostics: diagnostics,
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
	// A minus sign immediately after a digit, letter, or closing paren is a range/hyphen, not unary minus.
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
// Space separators are consumed only when followed by exactly 3 digits so
// adjacent unrelated numbers are never merged.
func scanNumberToken(text string, pos int, maxDigits int) (int, bool) {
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
		// Leading decimal separator like ".75" (must not be preceded by a digit or letter).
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

	// Enforce digit scan bound (allow slightly above maxDigits so interpretNumber returns LimitError cleanly).
	scanDigitCap := maxDigits + 1
	if scanDigitCap < 2 {
		scanDigitCap = 2
	}

	for cur < n {
		r, w := utf8.DecodeRuneInString(text[cur:])
		if _, sc, ok := decodeDigit(r); ok {
			if script != scriptNone && sc != script {
				// Stop or include? Include so interpretNumber rejects mixed-script token cleanly.
				cur += w
				digits++
				if digits > scanDigitCap {
					// Consume remaining contiguous digits up to reasonable cap to report LimitError.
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
			cur += w
			digits++
			if digits > scanDigitCap {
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
			// exactly 3 digits of the same script (not 4+ digits, not 1-2 digits).
			nextPos := cur + w
			cnt, end3 := countScriptDigits(text, nextPos, script, 4)
			if cnt == 3 {
				cur = end3
				digits += 3
				continue
			}
			break
		}

		// Non-space separator (., ,, ٫, ٬, ', ’): consume only if immediately followed by a digit.
		nextPos := cur + w
		if nextPos < n {
			nr, _ := utf8.DecodeRuneInString(text[nextPos:])
			if _, _, ok := decodeDigit(nr); ok {
				cur = nextPos
				continue
			}
		}
		break
	}

	return cur, digits > 0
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

func matchEuroInfix(text string, numEnd int) (frac string, curSpan Span, newEnd int, ok bool) {
	curPos := skipInlineSpaces(text, numEnd)
	if curPos >= len(text) || !strings.HasPrefix(text[curPos:], "€") {
		return "", Span{}, numEnd, false
	}
	euroLen := len("€")
	afterEuro := skipInlineSpaces(text, curPos+euroLen)
	// Must have exactly 2 ASCII digits immediately after € (optional space),
	// and NOT followed by another digit or another currency symbol (so "99 € 79 €" stays two prices).
	cnt, end2 := countScriptDigits(text, afterEuro, scriptASCII, 3)
	if cnt != 2 {
		return "", Span{}, numEnd, false
	}
	// Check that after those 2 digits there isn't a currency symbol (like "99 € 79 €").
	afterFrac := skipInlineSpaces(text, end2)
	if _, hasNextCur := matchCurrencyAt(text, afterFrac, DefaultMaxCurrencyLen); hasNextCur {
		return "", Span{}, numEnd, false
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
	// Parse intRaw as an integer (allowing grouping separators).
	pn, err := interpretNumber(intRaw, false, numberConfig{
		decSep:    sepNone,
		grpSep:    cfg.grpSep,
		strict:    cfg.strict,
		heuristic: HeuristicGroupThree, // before €99, "1,235" is unambiguously thousands grouping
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

func isCurrencyPrefixForNextNumber(text string, numEnd, curStart, curEnd, maxCurLen int) bool {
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
	// If the currency is tightly attached to the next number (no space) and separated
	// from the previous number (e.g. "2 $50"), it is a prefix for the next number.
	if curStart > numEnd && pos == curEnd {
		return true
	}
	// Check the next number: if it is in a rejected context (e.g. "-5%" in "5 833,00 € -5%")
	// or already has its own suffix currency (e.g. "99 € 79 €"), this currency belongs to the previous number.
	if nextNumEnd, ok := scanNumberToken(text, pos, DefaultMaxDigits); ok {
		if isRejectedNumericContext(text, pos, nextNumEnd, true) {
			return false
		}
		afterNext := skipInlineSpaces(text, nextNumEnd)
		if _, hasOwnSuffix := matchCurrencyAt(text, afterNext, maxCurLen); hasOwnSuffix {
			return false
		}
	}
	return true
}

func isRejectedNumericContext(text string, start, end int, hasCurrency bool) bool {
	// Check character immediately before numeric token.
	if start > 0 {
		prev, _ := utf8.DecodeLastRuneInString(text[:start])
		// Reject alphanumeric identifiers like "SKU123", "v1.2", "0x1F" when not preceded by a currency token.
		if !hasCurrency && (unicode.IsLetter(prev) || prev == '_') {
			return true
		}
		// Reject timestamps like "12:30" or dates like "2026-12-06" / "12/06/2026".
		if prev == ':' || prev == '/' {
			return true
		}
		if prev == '-' && !hasCurrency {
			// Check if preceded by digits (e.g. "2026-12" or "ABC-123").
			if start >= 2 {
				pp, _ := utf8.DecodeLastRuneInString(text[:start-1])
				if unicode.IsDigit(pp) || unicode.IsLetter(pp) {
					return true
				}
			}
		}
	}

	// Check character immediately after numeric token.
	if end < len(text) {
		next, w := utf8.DecodeRuneInString(text[end:])
		// Reject percentages like "25%" or "25 %".
		if next == '%' || next == '\uFF05' {
			return true
		}
		// Reject scientific notation like "1.5e10" or "3E-4".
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
		// Reject timestamps ("12:30") and date slashes ("12/06/2026") unless currency-anchored (e.g. "$10/mo" is valid!).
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
		// Reject date hyphens like "2026-12-06" when immediately followed by '-' + digit without currency.
		if next == '-' && !hasCurrency {
			if end+w < len(text) {
				nr, _ := utf8.DecodeRuneInString(text[end+w:])
				if _, _, isDig := decodeDigit(nr); isDig {
					return true
				}
			}
		}
		// Reject alphanumeric suffixes like "123ABC" unless it's a recognized currency token (like "100USD" or "100zł").
		if unicode.IsLetter(next) || next == '_' {
			if _, ok := matchCurrencyAt(text, end, DefaultMaxCurrencyLen); !ok {
				return true
			}
		}
	}

	// Also reject space + '%' (e.g. "25 %").
	sp := skipInlineSpaces(text, end)
	if sp < len(text) && (text[sp] == '%' || strings.HasPrefix(text[sp:], "\uFF05")) {
		return true
	}

	return false
}

func isFollowedByMeasurementUnit(text string, end int) bool {
	pos := skipInlineSpaces(text, end)
	if pos >= len(text) {
		return false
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
		return false
	}
	unit := strings.ToLower(text[pos:uEnd])
	_, ok := measurementUnits[unit]
	return ok
}

func matchPhoneNumberEnd(text string, start, end int, hasSign bool) (int, bool) {
	// "+91 98765 43210": leading '+' followed by country code and space/hyphen-separated digit groups.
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
		// Ensure boundary before URL.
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
