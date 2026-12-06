package priced

import (
	"errors"
	"testing"
)

func TestInterpretNumberUnambiguous(t *testing.T) {
	defaultCfg := numberConfig{maxDigits: DefaultMaxDigits, maxScale: DefaultMaxScale}

	tests := []struct {
		raw  string
		neg  bool
		want string
	}{
		{"1234567", false, "1234567"},
		{"1234567.89", false, "1234567.89"},
		{"1,234,567.89", false, "1234567.89"},
		{"1.234.567,89", false, "1234567.89"},
		{"12,34,567.89", false, "1234567.89"},
		{"1,25,000.50", false, "125000.50"},
		{"1,25,000", false, "125000"},
		{"1 234 567,89", false, "1234567.89"},
		{"1\u00a0234,56", false, "1234.56"},
		{"1\u202f234,56", false, "1234.56"},
		{"1'234.56", false, "1234.56"},
		{"1\u2019234.56", false, "1234.56"},
		{"١٬٢٣٤٫٥٦", false, "1234.56"},
		{"۱۲۳۴٫۵۶", false, "1234.56"},
		{"१,२५,०००.५०", false, "125000.50"},
		{"১,২৫,০০০.৫০", false, "125000.50"},
		{"１２３４．５６", false, "1234.56"},
		{"12.50", true, "-12.50"},
		{"0.123", false, "0.123"},
		{"0,250", false, "0.250"},
		{"1234.567", false, "1234.567"},
		{".75", false, "0.75"},
		{"1 234.567", false, "1234.567"},
		{"1,234,567", false, "1234567"},
		{"1.234.567", false, "1234567"},
	}

	for _, tc := range tests {
		res, err := interpretNumber(tc.raw, tc.neg, defaultCfg)
		if err != nil {
			t.Fatalf("interpretNumber(%q) unexpected err: %v", tc.raw, err)
		}
		if res.ambiguous {
			t.Fatalf("interpretNumber(%q) unexpectedly ambiguous: %+v", tc.raw, res.interpretations)
		}
		if res.amount.String() != tc.want {
			t.Errorf("interpretNumber(%q) = %q, want %q", tc.raw, res.amount.String(), tc.want)
		}
	}
}

func TestInterpretNumberAmbiguous(t *testing.T) {
	defaultCfg := numberConfig{maxDigits: DefaultMaxDigits, maxScale: DefaultMaxScale}

	for _, raw := range []string{"1,234", "1.234", "12,345", "140.600"} {
		res, err := interpretNumber(raw, false, defaultCfg)
		if err != nil {
			t.Fatalf("interpretNumber(%q) unexpected err: %v", raw, err)
		}
		if !res.ambiguous {
			t.Fatalf("interpretNumber(%q) expected ambiguous, got %q", raw, res.amount.String())
		}
		if len(res.interpretations) != 2 {
			t.Fatalf("interpretNumber(%q) interpretations = %d, want 2", raw, len(res.interpretations))
		}
	}

	// Explicit decimal separator resolves ambiguity
	resDot, err := interpretNumber("140.600", false, numberConfig{decSep: sepDot, maxDigits: 64, maxScale: 32})
	if err != nil || resDot.ambiguous || resDot.amount.String() != "140.600" {
		t.Errorf("decSep=. on 140.600 got %+v, %v", resDot, err)
	}
	resComma, err := interpretNumber("140.600", false, numberConfig{decSep: sepComma, maxDigits: 64, maxScale: 32})
	if err != nil || resComma.ambiguous || resComma.amount.String() != "140600" {
		t.Errorf("decSep=, on 140.600 got %+v, %v", resComma, err)
	}

	// Explicit heuristic resolves 1,234 -> 1234
	resHeur, err := interpretNumber("1,234", false, numberConfig{heuristic: HeuristicGroupThree, maxDigits: 64, maxScale: 32})
	if err != nil || resHeur.ambiguous || resHeur.amount.String() != "1234" {
		t.Errorf("HeuristicGroupThree on 1,234 got %+v, %v", resHeur, err)
	}
}

func TestInterpretNumberMalformed(t *testing.T) {
	defaultCfg := numberConfig{maxDigits: DefaultMaxDigits, maxScale: DefaultMaxScale}
	bad := []string{
		"", "1.2.3", "1,234,56", "1,23.45", "1..2", "1,,2", "12.", "12,",
		"123٠", // mixed ASCII + Arabic-Indic
		"1.2,3.4",
		"01,234,567",
	}
	for _, raw := range bad {
		_, err := interpretNumber(raw, false, defaultCfg)
		if !errors.Is(err, ErrMalformedNumber) {
			t.Errorf("interpretNumber(%q) err = %v, want ErrMalformedNumber", raw, err)
		}
	}
}
