package priced

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"testing"
)

// TestCTORegressionsMalformedTruncation verifies that malformed internal
// punctuation is never silently truncated into a smaller valid amount, while
// legitimate trailing sentence punctuation continues to work.
func TestCTORegressionsMalformedTruncation(t *testing.T) {
	malformed := []string{
		"$1,,234",
		"$1..234",
		"$12..50",
		"$1,234,,567",
		"$1.2.3",
		"€1,,99",
		"$1٢3",
		"€1.,50",
		"USD 10,.20",
		"$1,,234 and $50.00",
		"Total $50.00 (old $1..234)",
	}
	for _, in := range malformed {
		p, err := Parse(in)
		if !errors.Is(err, ErrMalformedNumber) {
			t.Errorf("Parse(%q) = %+v, err=%v; want ErrMalformedNumber", in, p, err)
		}
		if p.Amount.IsSet() {
			t.Errorf("Parse(%q) must not return a set Amount on malformed input", in)
		}
	}

	// Legitimate trailing sentence punctuation must continue working.
	validTrailing := []struct {
		input   string
		wantAmt string
		wantRaw string
	}{
		{"Price: $10.", "10", "$10"},
		{"Total is €19,99.", "19.99", "€19,99"},
		{"Costs $25, plus tax.", "25", "$25"},
		{"Only ₹500!", "500", "₹500"},
	}
	for _, tc := range validTrailing {
		p, err := Parse(tc.input)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected err: %v", tc.input, err)
		}
		if p.Amount.String() != tc.wantAmt || p.Raw != tc.wantRaw {
			t.Errorf("Parse(%q) = (%q, %q), want (%q, %q)", tc.input, p.Amount.String(), p.Raw, tc.wantAmt, tc.wantRaw)
		}
		assertValidPriceSpans(t, tc.input, p)
	}
}

// TestCTORegressionsQuantitySeparation verifies that space-separated quantities,
// inventory counts, units, and percentages are never absorbed into prices.
func TestCTORegressionsQuantitySeparation(t *testing.T) {
	tests := []struct {
		input   string
		wantAmt string
		wantCur string
		wantRaw string
	}{
		{"$10 123 items", "10", "$", "$10"},
		{"€20 500 available", "20", "€", "€20"},
		{"$50 100 units", "50", "$", "$50"},
		{"35 € 99 items", "35", "€", "35 €"},
		{"35 € 99%", "35", "€", "35 €"},
		{"2 $50", "50", "$", "$50"},
		{"$15 250 pcs left", "15", "$", "$15"},
		{"£40 120 reviews", "40", "£", "£40"},
		{"$10 200 g pack", "10", "$", "$10"},
		{"1 250 000 Ft / night", "1250000", "Ft", "1 250 000 Ft"},
		{"1 299,50 zł", "1299.50", "zł", "1 299,50 zł"},
		{"1,235€99", "1235.99", "€", "1,235€99"},
		{"enter or leave the EU with €10 000 in cash", "10000", "€", "€10 000"},
		{"annual allowance of €10 000 a year", "10000", "€", "€10 000"},
		{"compensation up to € 1 300 in total", "1300", "€", "€ 1 300"},
	}
	for _, tc := range tests {
		ps, err := Extract(tc.input)
		if err != nil {
			t.Fatalf("Extract(%q) unexpected err: %v", tc.input, err)
		}
		if len(ps) != 1 {
			t.Fatalf("Extract(%q) len = %d, want 1 (%+v)", tc.input, len(ps), ps)
		}
		if ps[0].Amount.String() != tc.wantAmt || ps[0].Currency != tc.wantCur || ps[0].Raw != tc.wantRaw {
			t.Errorf("Extract(%q) = (%q, %q, %q), want (%q, %q, %q)",
				tc.input, ps[0].Amount.String(), ps[0].Currency, ps[0].Raw,
				tc.wantAmt, tc.wantCur, tc.wantRaw)
		}
		assertValidPriceSpans(t, tc.input, ps[0])
	}
}

// TestCTORegressionsCurrencyConflictsAndHints verifies contradictory currency
// evidence, caller-hint precedence, and observed-currency span invariants.
func TestCTORegressionsCurrencyConflictsAndHints(t *testing.T) {
	conflicts := []string{
		"$100 EUR",
		"EUR $100",
		"€100 USD",
		"USD 100 CAD",
		"GBP €50.00",
		"£50.00 EUR",
		"₹500 USD",
	}
	for _, in := range conflicts {
		if p, err := Parse(in); !errors.Is(err, ErrConflictingCurrency) {
			t.Errorf("Parse(%q) = %+v, err=%v; want ErrConflictingCurrency", in, p, err)
		}
		res, err := ExtractDetailed(in, Options{})
		if err != nil {
			t.Errorf("ExtractDetailed(%q) unexpected err: %v", in, err)
		}
		if len(res.Prices) != 0 {
			t.Errorf("ExtractDetailed(%q) must not emit conflicting price: %+v", in, res.Prices)
		}
	}

	// Conflicting CurrencyHint vs explicit currency in source text.
	hintConflicts := []struct {
		input string
		hint  string
	}{
		{"€100", "USD"},
		{"$100", "EUR"},
		{"USD 50.00", "GBP"},
		{"1,235€99", "USD"},
		{"100 €", "$"},
	}
	for _, tc := range hintConflicts {
		if _, err := ParseWithOptions(tc.input, Options{CurrencyHint: tc.hint}); !errors.Is(err, ErrConflictingOptions) {
			t.Errorf("ParseWithOptions(%q, hint=%q) err=%v, want ErrConflictingOptions", tc.input, tc.hint, err)
		}
	}

	// Hinted currencyless input must NOT populate observed Currency or CurrencySpan.
	p, err := ParseWithOptions("100", Options{CurrencyHint: "$"})
	if err != nil {
		t.Fatalf("ParseWithOptions(100, $) err: %v", err)
	}
	if p.Currency != "" || p.CurrencySpan.IsValid() || !p.CurrencyFromHint || !p.CurrencyAmbiguous || p.CurrencyCode != "" {
		t.Errorf("ParseWithOptions(100, $) violated observed-currency contract: %+v", p)
	}

	p2, err := ParseWithOptions("100", Options{CurrencyHint: "USD"})
	if err != nil {
		t.Fatalf("ParseWithOptions(100, USD) err: %v", err)
	}
	if p2.Currency != "" || p2.CurrencySpan.IsValid() || !p2.CurrencyFromHint || p2.CurrencyAmbiguous || p2.CurrencyCode != "USD" {
		t.Errorf("ParseWithOptions(100, USD) violated observed-currency contract: %+v", p2)
	}

	// Compatible combo currencies continue to resolve cleanly.
	for _, tc := range []struct {
		in   string
		code string
	}{
		{"$100 USD", "USD"},
		{"USD $100", "USD"},
		{"$100 CAD", "CAD"},
		{"£50 GBP", "GBP"},
		{"¥500 JPY", "JPY"},
	} {
		got, err := Parse(tc.in)
		if err != nil || got.CurrencyCode != tc.code || got.CurrencyAmbiguous {
			t.Errorf("Parse(%q) = (%+v, %v), want code=%s", tc.in, got, err, tc.code)
		}
		assertValidPriceSpans(t, tc.in, got)
	}
}

// TestCTORegressionsConfigConsistencyAndOverflow verifies separator validation
// consistency across Arabic/dedicated-grouping/Euro-infix branches and math.MaxInt bounds.
func TestCTORegressionsConfigConsistencyAndOverflow(t *testing.T) {
	// Arabic decimal + mismatched explicit grouping separator
	if _, err := ParseWithOptions("SAR ١٬٢٣٤٫٥٦", Options{GroupingSeparator: " "}); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("Arabic decimal with mismatched GroupingSeparator err = %v, want ErrMalformedNumber", err)
	}
	// Space grouping + mismatched explicit grouping separator
	if _, err := ParseWithOptions("CHF 1 250.00", Options{GroupingSeparator: "'"}); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("Space grouping with apostrophe GroupingSeparator err = %v, want ErrMalformedNumber", err)
	}
	// Euro infix in strict mode with explicit DecimalSeparator
	if _, err := ParseWithOptions("1,235€99", Options{DecimalSeparator: ".", StrictFormatting: true}); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("Euro infix in StrictFormatting with DecimalSeparator=. err = %v, want ErrMalformedNumber", err)
	}

	// math.MaxInt limits must never overflow on 32-bit or 64-bit platforms.
	maxOpts := Options{
		Limits: Limits{
			MaxInputBytes:  math.MaxInt,
			MaxCandidates:  math.MaxInt,
			MaxResults:     math.MaxInt,
			MaxDigits:      math.MaxInt,
			MaxScale:       math.MaxInt,
			MaxCurrencyLen: math.MaxInt,
			MaxDiagnostics: math.MaxInt,
		},
	}
	p, err := ParseWithOptions("Only €1.299,99", maxOpts)
	if err != nil || p.Amount.String() != "1299.99" || p.CurrencyCode != "EUR" {
		t.Fatalf("ParseWithOptions with math.MaxInt limits failed: %+v, %v", p, err)
	}
	ps, err := ExtractWithOptions("Was $99.99, now $79.99", maxOpts)
	if err != nil || len(ps) != 2 {
		t.Fatalf("ExtractWithOptions with math.MaxInt limits failed: %+v, %v", ps, err)
	}
}

type independentCase struct {
	ID                  string   `json:"id"`
	Category            string   `json:"category"` // "single", "multi", "ambiguous", "negative", "malformed", "conflict"
	Input               string   `json:"input"`
	Locale              string   `json:"locale,omitempty"`
	CurrencyHint        string   `json:"currency_hint,omitempty"`
	AcctParens          bool     `json:"accounting_parens,omitempty"`
	WantAmounts         []string `json:"want_amounts,omitempty"`
	WantCurCodes        []string `json:"want_currency_codes,omitempty"`
	WantInterpretations []string `json:"want_interpretations,omitempty"`
	WantCurAmbig        bool     `json:"want_currency_ambiguous,omitempty"`
}

// TestIndependentCuratedCorpus evaluates Priced on the independently curated
// real-world corpus (testdata/independent_corpus.json), verifying exact amounts,
// currency codes, exact ambiguous interpretation values, malformed/conflict
// rejections, and UTF-8 byte spans.
func TestIndependentCuratedCorpus(t *testing.T) {
	data, err := os.ReadFile("testdata/independent_corpus.json")
	if err != nil {
		t.Fatalf("read independent_corpus.json: %v", err)
	}
	var cases []independentCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("unmarshal independent_corpus.json: %v", err)
	}
	if len(cases) < 100 {
		t.Fatalf("expected >= 100 independent curated cases, got %d", len(cases))
	}

	passed := 0
	for _, tc := range cases {
		opts := Options{
			Locale:                tc.Locale,
			CurrencyHint:          tc.CurrencyHint,
			AllowAccountingParens: tc.AcctParens,
		}
		switch tc.Category {
		case "single":
			p, err := ParseWithOptions(tc.Input, opts)
			if err != nil {
				t.Errorf("%s single %q failed: %v", tc.ID, tc.Input, err)
				continue
			}
			if p.Amount.String() != tc.WantAmounts[0] {
				t.Errorf("%s amount=%q, want %q", tc.ID, p.Amount.String(), tc.WantAmounts[0])
				continue
			}
			if len(tc.WantCurCodes) > 0 && p.CurrencyCode != tc.WantCurCodes[0] {
				t.Errorf("%s code=%q, want %q", tc.ID, p.CurrencyCode, tc.WantCurCodes[0])
				continue
			}
			if tc.WantCurAmbig && !p.CurrencyAmbiguous {
				t.Errorf("%s expected CurrencyAmbiguous=true", tc.ID)
				continue
			}
			assertValidPriceSpans(t, tc.Input, p)
		case "multi":
			ps, err := ExtractWithOptions(tc.Input, opts)
			if err != nil || len(ps) != len(tc.WantAmounts) {
				t.Errorf("%s multi %q got %d prices (err=%v), want %d", tc.ID, tc.Input, len(ps), err, len(tc.WantAmounts))
				continue
			}
			ok := true
			for i, wa := range tc.WantAmounts {
				if ps[i].Amount.String() != wa {
					t.Errorf("%s[%d] amount=%q, want %q", tc.ID, i, ps[i].Amount.String(), wa)
					ok = false
				}
				if i < len(tc.WantCurCodes) && ps[i].CurrencyCode != tc.WantCurCodes[i] {
					t.Errorf("%s[%d] code=%q, want %q", tc.ID, i, ps[i].CurrencyCode, tc.WantCurCodes[i])
					ok = false
				}
				assertValidPriceSpans(t, tc.Input, ps[i])
			}
			if !ok {
				continue
			}
		case "ambiguous":
			p, err := ParseWithOptions(tc.Input, opts)
			if len(tc.WantInterpretations) > 0 {
				if !errors.Is(err, ErrAmbiguousAmount) || !p.NumericAmbiguous || p.Amount.IsSet() {
					t.Errorf("%s expected ErrAmbiguousAmount on %q, got %+v, %v", tc.ID, tc.Input, p, err)
					continue
				}
				if len(p.Interpretations) != len(tc.WantInterpretations) {
					t.Errorf("%s got %d interpretations, want %d", tc.ID, len(p.Interpretations), len(tc.WantInterpretations))
					continue
				}
				for i, want := range tc.WantInterpretations {
					if p.Interpretations[i].Amount.String() != want {
						t.Errorf("%s interpretation[%d]=%q, want %q", tc.ID, i, p.Interpretations[i].Amount.String(), want)
					}
				}
			} else if tc.WantCurAmbig {
				if err != nil || !p.CurrencyAmbiguous || p.CurrencyCode != "" {
					t.Errorf("%s expected CurrencyAmbiguous on %q, got %+v, %v", tc.ID, tc.Input, p, err)
					continue
				}
			}
			assertValidPriceSpans(t, tc.Input, p)
		case "negative":
			if ps, err := ExtractWithOptions(tc.Input, opts); err != nil || len(ps) != 0 {
				t.Errorf("%s negative Extract false positive on %q: %+v, %v", tc.ID, tc.Input, ps, err)
				continue
			}
			if p, err := ParseWithOptions(tc.Input, opts); !errors.Is(err, ErrNoPrice) {
				t.Errorf("%s negative Parse false positive on %q: %+v, %v", tc.ID, tc.Input, p, err)
				continue
			}
		case "malformed":
			if p, err := ParseWithOptions(tc.Input, opts); !errors.Is(err, ErrMalformedNumber) {
				t.Errorf("%s malformed %q got (%+v, %v), want ErrMalformedNumber", tc.ID, tc.Input, p, err)
				continue
			}
		case "conflict":
			if p, err := ParseWithOptions(tc.Input, opts); !errors.Is(err, ErrConflictingCurrency) && !errors.Is(err, ErrConflictingOptions) {
				t.Errorf("%s conflict %q got (%+v, %v), want conflict error", tc.ID, tc.Input, p, err)
				continue
			}
		default:
			t.Fatalf("unknown category %q in %s", tc.Category, tc.ID)
		}
		passed++
	}
	t.Logf("IndependentCuratedCorpus: total=%d passed=%d (%.2f%%)", len(cases), passed, 100*float64(passed)/float64(len(cases)))
}
