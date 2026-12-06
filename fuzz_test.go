package priced

import (
	"testing"
	"unicode/utf8"
)

func FuzzParse(f *testing.F) {
	seeds := []string{
		"Only $1,299.99",
		"1.299,99 €",
		"₹1,25,000.50",
		"CHF 1'250.00",
		"1 299,50 zł",
		"¥12,500",
		"Was $99.99, now $79.99",
		"-$12.50",
		"$-12.50",
		"−€12,50",
		"(USD 100.00)",
		"١٬٢٣٤٫٥٦ ر.س",
		"￥１２３４．５６",
		"1,235€99",
		"5 833,00 € -5% 6 140,00 €",
		"Released on 2026-12-06",
		"192.168.1.1",
		"Version 1.2.3",
		"\xff\xfe$10.00",
		"$1,234",
		"12345678901234567890.123456789",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, input string) {
		p1, err1 := Parse(input)
		p2, err2 := Parse(input)

		// Determinism check
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("non-deterministic error for %q: %v vs %v", input, err1, err2)
		}
		if err1 == nil {
			if !p1.Amount.ExactEqual(p2.Amount) || p1.Start != p2.Start || p1.End != p2.End || p1.Raw != p2.Raw {
				t.Fatalf("non-deterministic Parse result for %q", input)
			}
			verifyFuzzSpan(t, input, p1)
		} else if p1.NumericAmbiguous {
			verifyFuzzSpan(t, input, p1)
			if p1.Amount.IsSet() {
				t.Fatalf("ambiguous Price must not have Amount set for %q", input)
			}
		}
	})
}

func FuzzExtract(f *testing.F) {
	seeds := []string{
		"Was $99.99, now $79.99",
		"€10–€20",
		"Shipping $5, total $45",
		"99 € 79 €",
		"🔥 €49,95 🎉 $1,234",
		"Product ID 12345, price $99.50",
		"(USD 100.00) and ($50.00)",
		"https://example.com/item/123?price=$99",
	}
	for _, s := range seeds {
		f.Add(s, false, false)
		f.Add(s, true, true)
	}

	f.Fuzz(func(t *testing.T, input string, allowCurrencyless, allowAcctParens bool) {
		opts := Options{
			AllowCurrencyless:     allowCurrencyless,
			AllowAccountingParens: allowAcctParens,
		}
		ps1, err1 := ExtractWithOptions(input, opts)
		ps2, err2 := ExtractWithOptions(input, opts)

		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("non-deterministic Extract error for %q: %v vs %v", input, err1, err2)
		}
		if err1 != nil {
			return
		}
		if len(ps1) != len(ps2) {
			t.Fatalf("non-deterministic Extract length for %q", input)
		}
		for i := range ps1 {
			verifyFuzzSpan(t, input, ps1[i])
			if i > 0 && ps1[i-1].End > ps1[i].Start {
				t.Fatalf("overlapping spans in %q: [%d:%d] and [%d:%d]", input, ps1[i-1].Start, ps1[i-1].End, ps1[i].Start, ps1[i].End)
			}
			if ps1[i].NumericAmbiguous && ps1[i].Amount.IsSet() {
				t.Fatalf("ambiguous extracted price has Amount set for %q", input)
			}
		}
	})
}

func FuzzParseAmount(f *testing.F) {
	for _, s := range []string{"0", "-0.00", "12.50", "12345678901234567890.123456789", ".75", "-999999999999999999999999.99", "abc", "1.2.3"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		a, err := ParseAmount(s)
		if err != nil {
			return
		}
		// Round-trip canonical string must be exact.
		b, err := ParseAmount(a.String())
		if err != nil {
			t.Fatalf("ParseAmount(a.String()=%q) failed: %v", a.String(), err)
		}
		if !a.ExactEqual(b) {
			t.Fatalf("round-trip mismatch: %q vs %q", a.String(), b.String())
		}
		if a.IsZero() && a.IsNegative() {
			t.Fatalf("zero amount must never be negative: %q", a.String())
		}
	})
}

func verifyFuzzSpan(t *testing.T, input string, p Price) {
	t.Helper()
	if p.Start < 0 || p.End < p.Start || p.End > len(input) {
		t.Fatalf("invalid span [%d:%d] for input len %d", p.Start, p.End, len(input))
	}
	if !utf8.ValidString(input[p.Start:p.End]) {
		t.Fatalf("span [%d:%d] splits UTF-8 code point", p.Start, p.End)
	}
	if input[p.Start:p.End] != p.Raw {
		t.Fatalf("span slice %q != Raw %q", input[p.Start:p.End], p.Raw)
	}
}
