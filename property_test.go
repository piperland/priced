package priced

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

// TestPropertyGeneratedExactRoundTrip generates 12,000 exact decimal cases across
// international formatting styles and Unicode digit systems, verifying exact
// round-trip recovery with zero binary floating-point oracle.
func TestPropertyGeneratedExactRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(20261206))

	type style struct {
		name      string
		grpSep    string
		decSep    string
		indian    bool
		digitBase rune // 0 for ASCII
		prefix    string
		suffix    string
		wantCode  string
		opts      Options
	}

	styles := []style{
		{name: "western_eur", grpSep: ",", decSep: ".", prefix: "€", wantCode: "EUR"},
		{name: "european_eur", grpSep: ".", decSep: ",", suffix: " €", wantCode: "EUR"},
		{name: "indian_inr", grpSep: ",", decSep: ".", indian: true, prefix: "₹", wantCode: "INR"},
		{name: "space_pln", grpSep: " ", decSep: ",", suffix: " zł", wantCode: "PLN"},
		{name: "nbsp_eur", grpSep: "\u00a0", decSep: ",", suffix: "\u00a0€", wantCode: "EUR"},
		{name: "nnbsp_eur", grpSep: "\u202f", decSep: ",", suffix: "\u202f€", wantCode: "EUR"},
		{name: "swiss_chf", grpSep: "'", decSep: ".", prefix: "CHF ", wantCode: "CHF"},
		{name: "typo_apos_chf", grpSep: "\u2019", decSep: ".", prefix: "CHF ", wantCode: "CHF"},
		{name: "arabic_sar", grpSep: "٬", decSep: "٫", digitBase: '\u0660', prefix: "SAR ", wantCode: "SAR"},
		{name: "persian_irr", grpSep: "٬", decSep: "٫", digitBase: '\u06F0', prefix: "IRR ", wantCode: "IRR"},
		{name: "devanagari_inr", grpSep: ",", decSep: ".", indian: true, digitBase: '\u0966', prefix: "₹", wantCode: "INR"},
		{name: "bengali_bdt", grpSep: ",", decSep: ".", indian: true, digitBase: '\u09E6', prefix: "৳", wantCode: "BDT"},
		{name: "fullwidth_usd", grpSep: "", decSep: "．", digitBase: '\uFF10', prefix: "US$", wantCode: "USD"},
		{name: "ungrouped_gbp", grpSep: "", decSep: ".", prefix: "GBP ", wantCode: "GBP"},
		{name: "locale_us_usd", grpSep: ",", decSep: ".", prefix: "$", wantCode: "USD", opts: Options{Locale: "en-US"}},
		{name: "locale_de_eur", grpSep: ".", decSep: ",", suffix: " €", wantCode: "EUR", opts: Options{Locale: "de-DE"}},
	}

	const totalCases = 12000
	for i := 0; i < totalCases; i++ {
		st := styles[i%len(styles)]

		// Generate exact integer and fractional digit strings.
		intLen := 1 + rng.Intn(18) // up to 18 digits (also test >64-bit)
		if i%25 == 0 {
			intLen = 20 + rng.Intn(16) // 20-35 digits: far beyond float64/int64
		}
		intDigits := randomDigits(rng, intLen, true)

		fracLen := 2
		switch i % 6 {
		case 0:
			fracLen = 0
		case 1:
			fracLen = 1
		case 2:
			fracLen = 2
		case 3:
			fracLen = 4
		case 4:
			fracLen = 6
		case 5:
			fracLen = 2
		}
		// Avoid single-separator 3-digit ambiguity when no locale is configured.
		if fracLen == 0 && st.grpSep != "" && st.opts.Locale == "" && (st.grpSep == "," || st.grpSep == ".") && intLen >= 4 && intLen <= 6 {
			fracLen = 2
		}

		fracDigits := ""
		if fracLen > 0 {
			fracDigits = randomDigits(rng, fracLen, false)
		}

		neg := i%7 == 0 && intDigits != "0"

		formatted := formatExactNumber(intDigits, fracDigits, st.grpSep, st.decSep, st.indian, st.digitBase)
		signStr := ""
		if neg {
			signStr = "-"
		}
		input := fmt.Sprintf("Item #%d: %s%s%s%s (in stock)", i, signStr, st.prefix, formatted, st.suffix)

		p, err := ParseWithOptions(input, st.opts)
		if err != nil {
			t.Fatalf("case %d (%s) ParseWithOptions(%q) err: %v", i, st.name, input, err)
		}

		wantStr := intDigits
		if fracDigits != "" {
			wantStr += "." + fracDigits
		}
		if neg {
			wantStr = "-" + wantStr
		}
		wantAmt, err := ParseAmount(wantStr)
		if err != nil {
			t.Fatalf("case %d want ParseAmount(%q) err: %v", i, wantStr, err)
		}

		if !p.Amount.ExactEqual(wantAmt) {
			t.Fatalf("case %d (%s) input=%q got Amount=%q, want %q", i, st.name, input, p.Amount.String(), wantAmt.String())
		}
		if p.CurrencyCode != st.wantCode {
			t.Fatalf("case %d (%s) input=%q got CurrencyCode=%q, want %q", i, st.name, input, p.CurrencyCode, st.wantCode)
		}
		assertValidPriceSpans(t, input, p)
	}
}

func TestPropertyCurrencyAmbiguityNeverInventsISO(t *testing.T) {
	ambigInputs := []string{
		"$19.99", "$1,299.99", "¥500", "£42.50", "199 kr", "Rs. 450.00", "Fr. 89.50",
		"￥1200", "￡99.95", "＄25.00", "₨ 750.00",
	}
	for _, in := range ambigInputs {
		p, err := Parse(in)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected err: %v", in, err)
		}
		if p.CurrencyCode != "" {
			t.Errorf("Parse(%q) invented CurrencyCode=%q without context", in, p.CurrencyCode)
		}
		if !p.CurrencyAmbiguous {
			t.Errorf("Parse(%q) expected CurrencyAmbiguous=true", in)
		}
		if len(p.CandidateCurrencies) < 2 {
			t.Errorf("Parse(%q) expected >=2 CandidateCurrencies, got %v", in, p.CandidateCurrencies)
		}
		assertValidPriceSpans(t, in, p)
	}
}

func TestPropertyDeterminismAndNonOverlap(t *testing.T) {
	inputs := []string{
		"Was $99.99, now $79.99; save 20%!",
		"Prices: €1.299,99, CHF 1'250.00, ₹1,25,000.50, and 1 299,50 zł.",
		"🔥 €10–€20 | $1,234 | ¥12,500 | GBP 45.00",
	}
	for _, in := range inputs {
		first, err := Extract(in)
		if err != nil {
			t.Fatalf("Extract(%q) err: %v", in, err)
		}
		for rep := 0; rep < 20; rep++ {
			got, err := Extract(in)
			if err != nil {
				t.Fatalf("Extract(%q) rep %d err: %v", in, rep, err)
			}
			if len(got) != len(first) {
				t.Fatalf("non-deterministic count for %q", in)
			}
			for j := range got {
				if got[j].Raw != first[j].Raw || got[j].Start != first[j].Start || got[j].End != first[j].End || got[j].Amount.String() != first[j].Amount.String() {
					t.Fatalf("non-deterministic result at %d for %q", j, in)
				}
				assertValidPriceSpans(t, in, got[j])
				if j > 0 && got[j-1].End > got[j].Start {
					t.Fatalf("overlapping spans: [%d:%d] and [%d:%d]", got[j-1].Start, got[j-1].End, got[j].Start, got[j].End)
				}
			}
		}
	}
}

func TestPropertyConcurrencySafety(t *testing.T) {
	inputs := []string{
		"Only €1.299,99",
		"Was $99.99, now $79.99",
		"₹1,25,000.50",
		"CHF 1'250.00",
		"1 299,50 zł",
		"$1,234",
		"ر.س ١٬٢٣٤٫٥٦",
		"No price 2026-12-06 v1.2.3 192.168.1.1",
	}

	var wg sync.WaitGroup
	for g := 0; g < 32; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for iter := 0; iter < 100; iter++ {
				in := inputs[(id+iter)%len(inputs)]
				_, _ = Parse(in)
				ps, err := Extract(in)
				if err != nil {
					t.Errorf("concurrent Extract(%q) err: %v", in, err)
					return
				}
				for _, p := range ps {
					assertValidPriceSpans(t, in, p)
				}
			}
		}(g)
	}
	wg.Wait()
}

func assertValidPriceSpans(t *testing.T, input string, p Price) {
	t.Helper()
	if p.Start < 0 || p.End < p.Start || p.End > len(input) {
		t.Fatalf("invalid Price span [%d:%d] for len %d", p.Start, p.End, len(input))
	}
	if !utf8.ValidString(input[p.Start:p.End]) {
		t.Fatalf("Price span [%d:%d] splits UTF-8 code point", p.Start, p.End)
	}
	if input[p.Start:p.End] != p.Raw {
		t.Fatalf("Price span [%d:%d] = %q != Raw %q", p.Start, p.End, input[p.Start:p.End], p.Raw)
	}
	if p.AmountSpan.IsValid() {
		if p.AmountSpan.Start < p.Start || p.AmountSpan.End > p.End {
			t.Fatalf("AmountSpan %+v outside Price span [%d:%d]", p.AmountSpan, p.Start, p.End)
		}
		if input[p.AmountSpan.Start:p.AmountSpan.End] != p.AmountText {
			t.Fatalf("AmountSpan mismatch: %q != %q", input[p.AmountSpan.Start:p.AmountSpan.End], p.AmountText)
		}
	}
	if p.CurrencySpan.IsValid() {
		if p.CurrencySpan.Start < p.Start || p.CurrencySpan.End > p.End {
			t.Fatalf("CurrencySpan %+v outside Price span [%d:%d]", p.CurrencySpan, p.Start, p.End)
		}
		if input[p.CurrencySpan.Start:p.CurrencySpan.End] != p.Currency {
			t.Fatalf("CurrencySpan mismatch: %q != %q", input[p.CurrencySpan.Start:p.CurrencySpan.End], p.Currency)
		}
	}
}

func randomDigits(rng *rand.Rand, n int, noLeadingZero bool) string {
	b := make([]byte, n)
	for i := 0; i < n; i++ {
		if i == 0 && noLeadingZero && n > 1 {
			b[i] = byte('1' + rng.Intn(9))
		} else {
			b[i] = byte('0' + rng.Intn(10))
		}
	}
	return string(b)
}

func formatExactNumber(intDigits, fracDigits, grpSep, decSep string, indian bool, digitBase rune) string {
	var intFormatted string
	if grpSep == "" || len(intDigits) <= 3 {
		intFormatted = intDigits
	} else if indian && len(intDigits) > 3 {
		// Last 3 digits, then 2-digit groups to the left.
		tail := intDigits[len(intDigits)-3:]
		head := intDigits[:len(intDigits)-3]
		var parts []string
		for len(head) > 2 {
			parts = append([]string{head[len(head)-2:]}, parts...)
			head = head[:len(head)-2]
		}
		if len(head) > 0 {
			parts = append([]string{head}, parts...)
		}
		parts = append(parts, tail)
		intFormatted = strings.Join(parts, grpSep)
	} else {
		var parts []string
		s := intDigits
		for len(s) > 3 {
			parts = append([]string{s[len(s)-3:]}, parts...)
			s = s[:len(s)-3]
		}
		if len(s) > 0 {
			parts = append([]string{s}, parts...)
		}
		intFormatted = strings.Join(parts, grpSep)
	}

	out := intFormatted
	if fracDigits != "" {
		out += decSep + fracDigits
	}
	if digitBase != 0 {
		var b strings.Builder
		for _, r := range out {
			if r >= '0' && r <= '9' {
				b.WriteRune(digitBase + (r - '0'))
			} else {
				b.WriteRune(r)
			}
		}
		out = b.String()
	}
	return out
}
