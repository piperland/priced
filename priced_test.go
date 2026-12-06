package priced

import (
	"errors"
	"testing"
)

func TestParseMandatoryCanonical(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		opts      Options
		wantAmt   string
		wantCur   string
		wantCode  string
		wantAmbig bool
		wantRaw   string
	}{
		{
			name:      "US dollar with comma grouping",
			input:     "Only $1,299.99",
			wantAmt:   "1299.99",
			wantCur:   "$",
			wantCode:  "",
			wantAmbig: true,
			wantRaw:   "$1,299.99",
		},
		{
			name:      "European euro suffix",
			input:     "1.299,99 €",
			wantAmt:   "1299.99",
			wantCur:   "€",
			wantCode:  "EUR",
			wantAmbig: false,
			wantRaw:   "1.299,99 €",
		},
		{
			name:      "European euro prefix",
			input:     "Only €1.299,99",
			wantAmt:   "1299.99",
			wantCur:   "€",
			wantCode:  "EUR",
			wantAmbig: false,
			wantRaw:   "€1.299,99",
		},
		{
			name:      "Indian rupee grouping",
			input:     "₹1,25,000.50",
			wantAmt:   "125000.50",
			wantCur:   "₹",
			wantCode:  "INR",
			wantAmbig: false,
			wantRaw:   "₹1,25,000.50",
		},
		{
			name:      "Swiss CHF apostrophe grouping",
			input:     "CHF 1'250.00",
			wantAmt:   "1250.00",
			wantCur:   "CHF",
			wantCode:  "CHF",
			wantAmbig: false,
			wantRaw:   "CHF 1'250.00",
		},
		{
			name:      "Polish zloty space grouping",
			input:     "1 299,50 zł",
			wantAmt:   "1299.50",
			wantCur:   "zł",
			wantCode:  "PLN",
			wantAmbig: false,
			wantRaw:   "1 299,50 zł",
		},
		{
			name:      "Yen/yuan ambiguous symbol with comma",
			input:     "¥12,500",
			opts:      Options{Locale: "ja-JP"},
			wantAmt:   "12500",
			wantCur:   "¥",
			wantCode:  "JPY",
			wantAmbig: false,
			wantRaw:   "¥12,500",
		},
		{
			name:      "Standalone currencyless decimal",
			input:     "1299.99",
			wantAmt:   "1299.99",
			wantCur:   "",
			wantCode:  "",
			wantAmbig: false,
			wantRaw:   "1299.99",
		},
		{
			name:      "Standalone currencyless space+comma",
			input:     "1 299,99",
			wantAmt:   "1299.99",
			wantCur:   "",
			wantCode:  "",
			wantAmbig: false,
			wantRaw:   "1 299,99",
		},
		{
			name:      "Signed negative before currency",
			input:     "-$12.50",
			wantAmt:   "-12.50",
			wantCur:   "$",
			wantCode:  "",
			wantAmbig: true,
			wantRaw:   "-$12.50",
		},
		{
			name:      "Signed negative after currency",
			input:     "$-12.50",
			wantAmt:   "-12.50",
			wantCur:   "$",
			wantCode:  "",
			wantAmbig: true,
			wantRaw:   "$-12.50",
		},
		{
			name:      "Unicode minus before euro",
			input:     "−€12,50",
			wantAmt:   "-12.50",
			wantCur:   "€",
			wantCode:  "EUR",
			wantAmbig: false,
			wantRaw:   "−€12,50",
		},
		{
			name:      "Plus pound",
			input:     "+£20",
			wantAmt:   "20",
			wantCur:   "£",
			wantCode:  "",
			wantAmbig: true,
			wantRaw:   "+£20",
		},
		{
			name:      "Accounting parens disabled by default",
			input:     "Shipping included ($5)",
			wantAmt:   "5",
			wantCur:   "$",
			wantCode:  "",
			wantAmbig: true,
			wantRaw:   "$5",
		},
		{
			name:      "Accounting parens enabled",
			input:     "(USD 100.00)",
			opts:      Options{AllowAccountingParens: true},
			wantAmt:   "-100.00",
			wantCur:   "USD",
			wantCode:  "USD",
			wantAmbig: false,
			wantRaw:   "(USD 100.00)",
		},
		{
			name:      "Euro infix decimal",
			input:     "1,235€99",
			wantAmt:   "1235.99",
			wantCur:   "€",
			wantCode:  "EUR",
			wantAmbig: false,
			wantRaw:   "1,235€99",
		},
		{
			name:      "Dollar disambiguated by suffix ISO",
			input:     "$100.50 CAD",
			wantAmt:   "100.50",
			wantCur:   "CAD",
			wantCode:  "CAD",
			wantAmbig: false,
			wantRaw:   "$100.50 CAD",
		},
		{
			name:      "Arabic-Indic digits and SAR",
			input:     "ر.س ١٬٢٣٤٫٥٦",
			wantAmt:   "1234.56",
			wantCur:   "ر.س",
			wantCode:  "SAR",
			wantAmbig: false,
			wantRaw:   "ر.س ١٬٢٣٤٫٥٦",
		},
		{
			name:      "Full-width digits with yen",
			input:     "￥１２３４．５６",
			wantAmt:   "1234.56",
			wantCur:   "￥",
			wantCode:  "",
			wantAmbig: true,
			wantRaw:   "￥１２３４．５６",
		},
		{
			name:      "Emoji surrounding price preserves exact UTF-8 byte span",
			input:     "🔥 Sale: €49,95 🎉",
			wantAmt:   "49.95",
			wantCur:   "€",
			wantCode:  "EUR",
			wantAmbig: false,
			wantRaw:   "€49,95",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParseWithOptions(tc.input, tc.opts)
			if err != nil {
				t.Fatalf("ParseWithOptions(%q) unexpected err: %v", tc.input, err)
			}
			if p.Amount.String() != tc.wantAmt {
				t.Errorf("Amount = %q, want %q", p.Amount.String(), tc.wantAmt)
			}
			if p.Currency != tc.wantCur {
				t.Errorf("Currency = %q, want %q", p.Currency, tc.wantCur)
			}
			if p.CurrencyCode != tc.wantCode {
				t.Errorf("CurrencyCode = %q, want %q", p.CurrencyCode, tc.wantCode)
			}
			if p.CurrencyAmbiguous != tc.wantAmbig {
				t.Errorf("CurrencyAmbiguous = %v, want %v", p.CurrencyAmbiguous, tc.wantAmbig)
			}
			if p.Raw != tc.wantRaw {
				t.Errorf("Raw = %q, want %q", p.Raw, tc.wantRaw)
			}
			if tc.input[p.Start:p.End] != p.Raw {
				t.Errorf("span [%d:%d] = %q, want %q", p.Start, p.End, tc.input[p.Start:p.End], p.Raw)
			}
		})
	}
}

func TestExtractMultipleAndRanges(t *testing.T) {
	tests := []struct {
		input string
		want  []struct {
			amt  string
			code string
			cur  string
		}
	}{
		{
			input: "Was $99.99, now $79.99",
			want: []struct{ amt, code, cur string }{
				{"99.99", "", "$"},
				{"79.99", "", "$"},
			},
		},
		{
			input: "€10–€20",
			want: []struct{ amt, code, cur string }{
				{"10", "EUR", "€"},
				{"20", "EUR", "€"},
			},
		},
		{
			input: "99 € 79 €",
			want: []struct{ amt, code, cur string }{
				{"99", "EUR", "€"},
				{"79", "EUR", "€"},
			},
		},
		{
			input: "2 items for €19.99",
			want: []struct{ amt, code, cur string }{
				{"19.99", "EUR", "€"},
			},
		},
		{
			input: "Save 20% — now $80",
			want: []struct{ amt, code, cur string }{
				{"80", "", "$"},
			},
		},
		{
			input: "Product ID 12345, price $99.50",
			want: []struct{ amt, code, cur string }{
				{"99.50", "", "$"},
			},
		},
		{
			input: "$10 per month for 12 months",
			want: []struct{ amt, code, cur string }{
				{"10", "", "$"},
			},
		},
		{
			input: "Shipping $5, total $45",
			want: []struct{ amt, code, cur string }{
				{"5", "", "$"},
				{"45", "", "$"},
			},
		},
	}

	for _, tc := range tests {
		got, err := Extract(tc.input)
		if err != nil {
			t.Fatalf("Extract(%q) unexpected err: %v", tc.input, err)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("Extract(%q) len = %d, want %d (%+v)", tc.input, len(got), len(tc.want), got)
		}
		for i, w := range tc.want {
			if got[i].Amount.String() != w.amt {
				t.Errorf("Extract(%q)[%d].Amount = %q, want %q", tc.input, i, got[i].Amount.String(), w.amt)
			}
			if got[i].CurrencyCode != w.code {
				t.Errorf("Extract(%q)[%d].CurrencyCode = %q, want %q", tc.input, i, got[i].CurrencyCode, w.code)
			}
			if got[i].Currency != w.cur {
				t.Errorf("Extract(%q)[%d].Currency = %q, want %q", tc.input, i, got[i].Currency, w.cur)
			}
			if tc.input[got[i].Start:got[i].End] != got[i].Raw {
				t.Errorf("Extract(%q)[%d] span mismatch", tc.input, i)
			}
		}
	}
}

func TestParseMultipleAndAmbiguousErrors(t *testing.T) {
	if _, err := Parse("Was $99.99, now $79.99"); !errors.Is(err, ErrMultiplePrices) {
		t.Errorf("Parse multiple prices err = %v, want ErrMultiplePrices", err)
	}

	p, err := Parse("$1,234")
	if !errors.Is(err, ErrAmbiguousAmount) {
		t.Fatalf("Parse($1,234) err = %v, want ErrAmbiguousAmount", err)
	}
	if !p.NumericAmbiguous || len(p.Interpretations) != 2 {
		t.Errorf("Parse($1,234) expected 2 interpretations, got %+v", p)
	}
	if p.Amount.IsSet() {
		t.Errorf("Parse($1,234) ambiguous price must not set Amount")
	}

	// Yen without locale is BOTH currency-ambiguous and numeric-ambiguous for ¥12,500!
	p2, err := Parse("¥12,500")
	if !errors.Is(err, ErrAmbiguousAmount) {
		t.Fatalf("Parse(¥12,500) err = %v, want ErrAmbiguousAmount", err)
	}
	if !p2.CurrencyAmbiguous || p2.CurrencyCode != "" {
		t.Errorf("Parse(¥12,500) expected CurrencyAmbiguous=true, got %+v", p2)
	}

	// Conflicting options
	if _, err := ParseWithOptions("$100", Options{DecimalSeparator: ".", GroupingSeparator: "."}); !errors.Is(err, ErrConflictingOptions) {
		t.Errorf("same dec/grp err = %v, want ErrConflictingOptions", err)
	}
	if _, err := ParseWithOptions("$100", Options{Locale: "de-DE", DecimalSeparator: "."}); !errors.Is(err, ErrConflictingOptions) {
		t.Errorf("de-DE + dec=. err = %v, want ErrConflictingOptions", err)
	}
	if _, err := ParseWithOptions("$100", Options{Locale: "xx-ZZ"}); !errors.Is(err, ErrUnsupportedOption) {
		t.Errorf("unknown locale err = %v, want ErrUnsupportedOption", err)
	}
	if _, err := ParseWithOptions("$100", Options{CurrencyHint: "INVALID"}); !errors.Is(err, ErrUnsupportedOption) {
		t.Errorf("unknown CurrencyHint err = %v, want ErrUnsupportedOption", err)
	}
}

func TestNonPriceRejection(t *testing.T) {
	negatives := []string{
		"",
		"   ",
		"No price here",
		"Released on 2026-12-06",
		"Version 1.2.3",
		"Discount: 25%",
		"50% OFF",
		"Call +91 98765 43210",
		"192.168.1.1",
		"Package weight: 1,250 g",
		"SKU 123456789",
		"https://example.com/item/12345?price=$99",
		"Meeting at 14:30:00",
		"1.5e10",
		"CALL 100",
		"COUNTRY 50",
		"try 30 days free",
	}

	for _, in := range negatives {
		if p, err := Parse(in); !errors.Is(err, ErrNoPrice) {
			t.Errorf("Parse(%q) = %+v, %v; want ErrNoPrice", in, p, err)
		}
		if ps, err := Extract(in); err != nil || len(ps) != 0 {
			t.Errorf("Extract(%q) = %+v, %v; want empty", in, ps, err)
		}
	}
}
