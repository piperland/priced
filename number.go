package priced

import (
	"strings"
	"unicode/utf8"
)

// HeuristicMode selects an optional explicit disambiguation strategy when
// separator interpretation is genuinely ambiguous (such as "1,234" or "1.234").
type HeuristicMode uint8

const (
	// HeuristicNone is the conservative default: ambiguous numeric formats are
	// reported explicitly instead of guessed.
	HeuristicNone HeuristicMode = iota

	// HeuristicGroupThree treats a single '.' or ',' followed by exactly 3 digits
	// (e.g. "1,234" or "1.234") as a thousands grouping separator, matching
	// Python price-parser's default heuristic.
	HeuristicGroupThree
)

type numberConfig struct {
	decSep    sepKind // sepNone if unspecified
	grpSep    sepKind // sepNone if unspecified
	strict    bool
	heuristic HeuristicMode
	maxDigits int
	maxScale  int
}

type sepToken struct {
	kind sepKind
	raw  string
}

type parsedNumber struct {
	amount          Amount
	ambiguous       bool
	interpretations []Interpretation
}

// interpretNumber parses a validated numeric substring (without sign or currency)
// into either a single exact Amount or structured ambiguous Interpretations.
func interpretNumber(raw string, neg bool, cfg numberConfig) (parsedNumber, error) {
	if raw == "" {
		return parsedNumber{}, ErrMalformedNumber
	}

	var (
		groups        []string
		seps          []sepToken
		curGroup      strings.Builder
		script        digitScript
		totalDigits   int
		leadingSep    bool
		leadingSepTok sepToken
	)

	i := 0
	for i < len(raw) {
		r, w := utf8.DecodeRuneInString(raw[i:])
		if d, sc, ok := decodeDigit(r); ok {
			if script == scriptNone {
				script = sc
			} else if script != sc {
				// Reject mixed digit scripts inside a single number.
				return parsedNumber{}, ErrMalformedNumber
			}
			totalDigits++
			if cfg.maxDigits > 0 && totalDigits > cfg.maxDigits {
				return parsedNumber{}, &LimitError{Resource: "digits", Limit: cfg.maxDigits, Actual: totalDigits}
			}
			curGroup.WriteByte(d)
			i += w
			continue
		}

		sk := classifySep(r)
		if sk == sepNone {
			return parsedNumber{}, ErrMalformedNumber
		}

		tok := sepToken{kind: sk, raw: raw[i : i+w]}
		if curGroup.Len() == 0 {
			// Leading separator allowed only once (e.g. ".75" or ",75").
			if len(groups) == 0 && !leadingSep && (sk == sepDot || sk == sepComma || sk == sepArabicDec) {
				leadingSep = true
				leadingSepTok = tok
				i += w
				continue
			}
			// Consecutive separators (e.g. "1,,234" or "1..2").
			return parsedNumber{}, ErrMalformedNumber
		}

		groups = append(groups, curGroup.String())
		curGroup.Reset()
		seps = append(seps, tok)
		i += w
	}

	if curGroup.Len() == 0 {
		// Trailing separator with no following digits.
		return parsedNumber{}, ErrMalformedNumber
	}
	groups = append(groups, curGroup.String())

	if totalDigits == 0 {
		return parsedNumber{}, ErrMalformedNumber
	}

	// Leading decimal form like ".75" or ",75".
	if leadingSep {
		if len(seps) > 0 {
			return parsedNumber{}, ErrMalformedNumber
		}
		if cfg.decSep != sepNone && cfg.decSep != leadingSepTok.kind {
			return parsedNumber{}, ErrMalformedNumber
		}
		if cfg.grpSep != sepNone && cfg.grpSep == leadingSepTok.kind {
			return parsedNumber{}, ErrMalformedNumber
		}
		frac := groups[0]
		if cfg.maxScale > 0 && len(frac) > cfg.maxScale {
			return parsedNumber{}, &LimitError{Resource: "scale", Limit: cfg.maxScale, Actual: len(frac)}
		}
		return parsedNumber{amount: newAmountNormalized(neg, "0", frac)}, nil
	}

	// Plain integer (no separators).
	if len(seps) == 0 {
		return parsedNumber{amount: newAmountNormalized(neg, groups[0], "")}, nil
	}

	// Classify separator kinds present.
	hasDot := false
	hasComma := false
	hasArabicDec := false
	hasArabicGrp := false
	hasSpace := false
	hasApos := false
	dotCount := 0
	commaCount := 0
	arabicDecCount := 0

	for _, s := range seps {
		switch s.kind {
		case sepDot:
			hasDot = true
			dotCount++
		case sepComma:
			hasComma = true
			commaCount++
		case sepArabicDec:
			hasArabicDec = true
			arabicDecCount++
		case sepArabicGrp:
			hasArabicGrp = true
		case sepSpace:
			hasSpace = true
		case sepApostrophe:
			hasApos = true
		}
	}

	// Reject multiple explicit Arabic decimal separators.
	if arabicDecCount > 1 {
		return parsedNumber{}, ErrMalformedNumber
	}

	// Case A: Explicit Arabic decimal separator (٫) is present.
	if hasArabicDec {
		last := seps[len(seps)-1]
		if last.kind != sepArabicDec {
			return parsedNumber{}, ErrMalformedNumber
		}
		if cfg.decSep != sepNone && cfg.decSep != sepArabicDec {
			return parsedNumber{}, ErrMalformedNumber
		}
		// Any earlier separators must be valid grouping separators of one kind.
		intGroups := groups[:len(groups)-1]
		if len(seps) > 1 {
			grpKind := seps[0].kind
			if grpKind != sepArabicGrp && grpKind != sepSpace && grpKind != sepComma && grpKind != sepDot {
				return parsedNumber{}, ErrMalformedNumber
			}
			for _, s := range seps[:len(seps)-1] {
				if s.kind != grpKind {
					return parsedNumber{}, ErrMalformedNumber
				}
			}
			if cfg.grpSep != sepNone && cfg.grpSep != grpKind {
				return parsedNumber{}, ErrMalformedNumber
			}
			if !isValidWesternGroups(intGroups) {
				return parsedNumber{}, ErrMalformedNumber
			}
		}
		frac := groups[len(groups)-1]
		return buildDecimalResult(neg, intGroups, frac, cfg.maxScale)
	}

	// Case B: Only unambiguous grouping separators (space, apostrophe, Arabic thousands).
	if !hasDot && !hasComma {
		// All separators must be of the same kind (e.g. don't mix space and apostrophe).
		grpKind := seps[0].kind
		for _, s := range seps[1:] {
			if s.kind != grpKind {
				return parsedNumber{}, ErrMalformedNumber
			}
		}
		if cfg.grpSep != sepNone && cfg.grpSep != grpKind {
			return parsedNumber{}, ErrMalformedNumber
		}
		if !isValidWesternGroups(groups) {
			return parsedNumber{}, ErrMalformedNumber
		}
		return buildIntegerResult(neg, groups), nil
	}

	// Case C: Dedicated grouping separator (space, apostrophe, ArabicGrp) + '.' or ','.
	if hasSpace || hasApos || hasArabicGrp {
		// Cannot have both dot and comma alongside space/apostrophe.
		if hasDot && hasComma {
			return parsedNumber{}, ErrMalformedNumber
		}
		last := seps[len(seps)-1]
		if last.kind != sepDot && last.kind != sepComma {
			return parsedNumber{}, ErrMalformedNumber
		}
		if (last.kind == sepDot && dotCount != 1) || (last.kind == sepComma && commaCount != 1) {
			return parsedNumber{}, ErrMalformedNumber
		}
		if cfg.decSep != sepNone && cfg.decSep != last.kind {
			return parsedNumber{}, ErrMalformedNumber
		}
		grpKind := seps[0].kind
		for _, s := range seps[:len(seps)-1] {
			if s.kind != grpKind {
				return parsedNumber{}, ErrMalformedNumber
			}
		}
		if cfg.grpSep != sepNone && cfg.grpSep != grpKind {
			return parsedNumber{}, ErrMalformedNumber
		}
		intGroups := groups[:len(groups)-1]
		if !isValidWesternGroups(intGroups) {
			return parsedNumber{}, ErrMalformedNumber
		}
		frac := groups[len(groups)-1]
		return buildDecimalResult(neg, intGroups, frac, cfg.maxScale)
	}

	// Case D: Both '.' and ',' are present (mixed separators).
	if hasDot && hasComma {
		last := seps[len(seps)-1]
		decKind := last.kind
		var grpKind sepKind
		if decKind == sepDot {
			if dotCount != 1 {
				return parsedNumber{}, ErrMalformedNumber
			}
			grpKind = sepComma
		} else {
			if commaCount != 1 {
				return parsedNumber{}, ErrMalformedNumber
			}
			grpKind = sepDot
		}
		// Ensure all earlier separators are grpKind (no interleaving like 1.2,3.4).
		for _, s := range seps[:len(seps)-1] {
			if s.kind != grpKind {
				return parsedNumber{}, ErrMalformedNumber
			}
		}
		if cfg.decSep != sepNone && cfg.decSep != decKind {
			return parsedNumber{}, ErrMalformedNumber
		}
		if cfg.grpSep != sepNone && cfg.grpSep != grpKind {
			return parsedNumber{}, ErrMalformedNumber
		}
		intGroups := groups[:len(groups)-1]
		validGrp := isValidWesternGroups(intGroups) || (grpKind == sepComma && isValidIndianGroups(intGroups))
		if !validGrp {
			return parsedNumber{}, ErrMalformedNumber
		}
		frac := groups[len(groups)-1]
		return buildDecimalResult(neg, intGroups, frac, cfg.maxScale)
	}

	// Case E: Only '.' or only ',' is present.
	onlyKind := seps[0].kind
	onlyRaw := seps[0].raw

	// E1: Appears 2 or more times -> must be a grouping separator.
	if len(seps) >= 2 {
		if cfg.decSep != sepNone && cfg.decSep == onlyKind {
			return parsedNumber{}, ErrMalformedNumber
		}
		if cfg.grpSep != sepNone && cfg.grpSep != onlyKind {
			return parsedNumber{}, ErrMalformedNumber
		}
		validGrp := isValidWesternGroups(groups) || (onlyKind == sepComma && isValidIndianGroups(groups))
		if !validGrp {
			return parsedNumber{}, ErrMalformedNumber
		}
		return buildIntegerResult(neg, groups), nil
	}

	// E2: Appears exactly once (len(seps) == 1, len(groups) == 2).
	left, right := groups[0], groups[1]

	// Explicit decimal separator configuration.
	if cfg.decSep != sepNone {
		if cfg.decSep == onlyKind {
			return buildDecimalResult(neg, []string{left}, right, cfg.maxScale)
		}
		// Configured decimal is the other separator, so this one must be grouping.
		if !isValidSingleGroup(left, right) {
			return parsedNumber{}, ErrMalformedNumber
		}
		return buildIntegerResult(neg, groups), nil
	}

	// Explicit grouping separator configuration.
	if cfg.grpSep != sepNone {
		if cfg.grpSep == onlyKind {
			if !isValidSingleGroup(left, right) {
				return parsedNumber{}, ErrMalformedNumber
			}
			return buildIntegerResult(neg, groups), nil
		}
		// Configured grouping is the other separator, so this one must be decimal.
		return buildDecimalResult(neg, []string{left}, right, cfg.maxScale)
	}

	// Unconfigured (no explicit decimal/grouping/locale hint).
	// If right does not have 3 digits, it cannot be a standard thousands group -> decimal.
	if len(right) != 3 {
		return buildDecimalResult(neg, []string{left}, right, cfg.maxScale)
	}

	// len(right) == 3.
	// If left cannot be a valid leading thousands group (e.g. "0", "00", "1234"), it must be decimal.
	if !isValidSingleGroup(left, right) {
		return buildDecimalResult(neg, []string{left}, right, cfg.maxScale)
	}

	// Both thousands grouping (e.g. 1234) and 3-decimal fraction (e.g. 1.234) are plausible.
	if cfg.heuristic == HeuristicGroupThree {
		return buildIntegerResult(neg, groups), nil
	}

	grpAmt := buildIntegerResult(neg, groups).amount
	decRes, err := buildDecimalResult(neg, []string{left}, right, cfg.maxScale)
	if err != nil {
		return parsedNumber{}, err
	}

	return parsedNumber{
		ambiguous: true,
		interpretations: []Interpretation{
			{
				Amount:            grpAmt,
				GroupingSeparator: onlyRaw,
				Pattern:           "western_grouping",
			},
			{
				Amount:           decRes.amount,
				DecimalSeparator: onlyRaw,
				Pattern:          "decimal",
			},
		},
	}, nil
}

func isValidSingleGroup(left, right string) bool {
	if len(right) != 3 {
		return false
	}
	if len(left) < 1 || len(left) > 3 {
		return false
	}
	// Leading zero like "0,123" or "01,234" is never valid thousands grouping.
	if left[0] == '0' {
		return false
	}
	return true
}

func isValidWesternGroups(groups []string) bool {
	if len(groups) < 2 {
		return false
	}
	first := groups[0]
	if len(first) < 1 || len(first) > 3 || first[0] == '0' {
		return false
	}
	for i := 1; i < len(groups); i++ {
		if len(groups[i]) != 3 {
			return false
		}
	}
	return true
}

// isValidIndianGroups validates Indian numbering system grouping:
// e.g. 1,25,000 (1-2 digits, then one or more 2-digit groups, then a 3-digit group).
func isValidIndianGroups(groups []string) bool {
	if len(groups) < 3 {
		return false
	}
	first := groups[0]
	if len(first) < 1 || len(first) > 2 || first[0] == '0' {
		return false
	}
	for i := 1; i < len(groups)-1; i++ {
		if len(groups[i]) != 2 {
			return false
		}
	}
	return len(groups[len(groups)-1]) == 3
}

func buildIntegerResult(neg bool, groups []string) parsedNumber {
	intPart := strings.Join(groups, "")
	return parsedNumber{amount: newAmountNormalized(neg, intPart, "")}
}

func buildDecimalResult(neg bool, intGroups []string, frac string, maxScale int) (parsedNumber, error) {
	if maxScale > 0 && len(frac) > maxScale {
		return parsedNumber{}, &LimitError{Resource: "scale", Limit: maxScale, Actual: len(frac)}
	}
	intPart := strings.Join(intGroups, "")
	return parsedNumber{amount: newAmountNormalized(neg, intPart, frac)}, nil
}
