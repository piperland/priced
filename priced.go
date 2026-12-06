// Package priced extracts exact monetary amounts and currency information from
// unstructured, internationally formatted text.
//
// Priced preserves exact decimal values without using binary floating-point
// internally, reports numeric and currency ambiguities explicitly rather than
// guessing, and preserves exact zero-based UTF-8 byte offsets into the original
// input string.
package priced

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// Parse extracts a single monetary expression from text using default options.
//
// If no monetary expression is found, Parse returns ErrNoPrice.
// If more than one monetary expression is found, Parse returns ErrMultiplePrices;
// callers expecting multiple prices should use Extract or ExtractWithOptions.
// If a monetary expression has contradictory adjacent currency markers (such as
// "$100 EUR" or "EUR $100"), Parse returns ErrConflictingCurrency.
// If a monetary expression has a malformed numeric format (such as "$1,,234" or
// "$1.2.3"), Parse returns ErrMalformedNumber rather than silently truncating
// or ignoring it.
// If the single extracted price has an ambiguous numeric format (for example,
// "$1,234" without locale or separator hints), Parse returns the partially
// populated Price (with NumericAmbiguous == true and Interpretations populated)
// together with an error wrapping ErrAmbiguousAmount.
//
// Parse also accepts standalone currencyless numeric strings (for example,
// "1299.99" or "1 299,99") when the entire trimmed input is a single numeric
// expression.
func Parse(text string) (Price, error) {
	return ParseWithOptions(text, Options{})
}

// ParseWithOptions extracts a single monetary expression from text using opts.
func ParseWithOptions(text string, opts Options) (Price, error) {
	ro, err := resolveOptions(opts)
	if err != nil {
		return Price{}, err
	}

	res, err := scanText(text, ro)
	if err != nil {
		return Price{}, err
	}

	// Never silently claim a uniquely valid single price when a conflicting-currency
	// or malformed monetary candidate was encountered in the same input.
	if res.hasConflictingCurrency {
		return Price{}, ErrConflictingCurrency
	}
	if res.hasMalformedMonetary {
		return Price{}, ErrMalformedNumber
	}

	// If no currency-anchored price was found and currencyless was not already enabled,
	// check whether the entire trimmed input is a single standalone numeric expression.
	if len(res.Prices) == 0 && !ro.allowCurrencyless {
		if p, ok, errStandalone := parseStandaloneNumeric(text, ro); errStandalone != nil {
			return p, errStandalone
		} else if ok {
			return p, nil
		}
		return Price{}, ErrNoPrice
	}

	if len(res.Prices) == 0 {
		return Price{}, ErrNoPrice
	}
	if len(res.Prices) > 1 {
		return Price{}, ErrMultiplePrices
	}

	p := res.Prices[0]
	if p.NumericAmbiguous {
		return p, &AmbiguousAmountError{
			Raw:             p.Raw,
			Interpretations: p.Interpretations,
		}
	}
	return p, nil
}

// Extract finds all monetary expressions in text using default options,
// preserving their order and exact original UTF-8 byte spans.
//
// By default, Extract requires currency evidence so ordinary numbers in prose
// (dates, IDs, quantities, percentages, versions) are not mistaken for prices.
// Numerically ambiguous monetary expressions (such as "$1,234") are returned
// with NumericAmbiguous == true, an unset Amount, and all plausible readings in
// Interpretations rather than being silently guessed or discarded.
func Extract(text string) ([]Price, error) {
	return ExtractWithOptions(text, Options{})
}

// ExtractWithOptions finds all monetary expressions in text using opts.
func ExtractWithOptions(text string, opts Options) ([]Price, error) {
	res, err := ExtractDetailed(text, opts)
	if err != nil {
		return nil, err
	}
	return res.Prices, nil
}

// ExtractDetailed extracts all monetary expressions in text along with bounded
// non-sensitive diagnostics about candidate evaluation, conflicts, and ambiguities.
func ExtractDetailed(text string, opts Options) (ExtractResult, error) {
	ro, err := resolveOptions(opts)
	if err != nil {
		return ExtractResult{}, err
	}
	return scanText(text, ro)
}

func parseStandaloneNumeric(text string, ro resolvedOptions) (Price, bool, error) {
	start := 0
	for start < len(text) {
		r, w := utf8.DecodeRuneInString(text[start:])
		if !isStandaloneTrimSpace(r) {
			break
		}
		start += w
	}
	end := len(text)
	for end > start {
		r, w := utf8.DecodeLastRuneInString(text[:end])
		if !isStandaloneTrimSpace(r) {
			break
		}
		end -= w
	}
	if start >= end {
		return Price{}, false, nil
	}

	pos := start
	limitEnd := end
	acctParen := false
	signNeg := false

	if ro.allowAccountingParen && text[pos] == '(' && text[limitEnd-1] == ')' {
		acctParen = true
		signNeg = true
		pos++
		limitEnd--
		for pos < limitEnd {
			r, w := utf8.DecodeRuneInString(text[pos:limitEnd])
			if !isInlineSpace(r) {
				break
			}
			pos += w
		}
		for limitEnd > pos {
			r, w := utf8.DecodeLastRuneInString(text[pos:limitEnd])
			if !isInlineSpace(r) {
				break
			}
			limitEnd -= w
		}
	}

	if pos >= limitEnd {
		return Price{}, false, nil
	}

	if !acctParen {
		r, w := utf8.DecodeRuneInString(text[pos:limitEnd])
		if isMinusRune(r) {
			signNeg = true
			pos += w
		} else if isPlusRune(r) {
			pos += w
		}
	}

	if pos >= limitEnd {
		return Price{}, false, nil
	}

	numEnd, ok := scanNumberToken(text[:limitEnd], pos, ro.limits.MaxDigits, false, ro.limits.MaxCurrencyLen)
	if !ok || numEnd != limitEnd {
		return Price{}, false, nil
	}

	pn, err := interpretNumber(text[pos:numEnd], signNeg, ro.numCfg)
	if err != nil {
		if _, isLim := err.(*LimitError); isLim {
			return Price{}, false, err
		}
		return Price{}, false, nil
	}

	// Never populate observed Currency with a hint absent from source.
	var curCode string
	var curAmbig, curHinted bool
	var curCands []string
	if ro.hintCode != "" {
		curCode = ro.hintCode
		curHinted = true
		curCands = []string{ro.hintCode}
	} else if len(ro.hintCandidates) > 0 {
		curHinted = true
		curAmbig = len(ro.hintCandidates) > 1
		curCands = slices.Clone(ro.hintCandidates)
	}

	isNeg := signNeg
	if pn.amount.IsSet() {
		isNeg = pn.amount.IsNegative()
	}

	p := Price{
		Amount:              pn.amount,
		AmountText:          text[pos:numEnd],
		Currency:            "",
		CurrencyCode:        curCode,
		CurrencyAmbiguous:   curAmbig,
		CurrencyFromHint:    curHinted,
		CandidateCurrencies: curCands,
		NumericAmbiguous:    pn.ambiguous,
		Interpretations:     pn.interpretations,
		Negative:            isNeg,
		Raw:                 text[start:end],
		Start:               start,
		End:                 end,
		AmountSpan:          Span{Start: pos, End: numEnd},
	}

	if pn.ambiguous {
		return p, true, &AmbiguousAmountError{
			Raw:             p.Raw,
			Interpretations: p.Interpretations,
		}
	}
	return p, true, nil
}

func isStandaloneTrimSpace(r rune) bool {
	return strings.ContainsRune(" \t\r\n\u00a0\u202f\u2009\u2007\u200e\u200f", r)
}
