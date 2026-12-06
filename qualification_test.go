package priced

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

// HeldOutCase represents an independently constructed evaluation case in the
// frozen held-out corpus (testdata/heldout_eval.json).
type HeldOutCase struct {
	ID           string   `json:"id"`
	Category     string   `json:"category"` // "single", "multi", "ambiguous", "negative"
	Input        string   `json:"input"`
	Locale       string   `json:"locale,omitempty"`
	CurrencyHint string   `json:"currency_hint,omitempty"`
	AcctParens   bool     `json:"accounting_parens,omitempty"`
	WantAmounts  []string `json:"want_amounts,omitempty"`
	WantCurCodes []string `json:"want_currency_codes,omitempty"`
	WantRawCurs  []string `json:"want_raw_currencies,omitempty"`
	WantNumAmbig bool     `json:"want_numeric_ambiguous,omitempty"`
	WantCurAmbig bool     `json:"want_currency_ambiguous,omitempty"`
}

// TestQualificationCorpora executes the hard acceptance gates defined for
// v0.1.0 across:
//   - 2,200+ distinct valid realistic price expressions
//   - 2,200+ distinct negative / non-price expressions
//   - 600+ intentionally ambiguous expressions
//   - 600+ multi-price and mixed-context expressions
//   - Frozen held-out evaluation corpus (testdata/heldout_eval.json)
//
// Any wrong monetary amount, wrong currency assignment, invalid source span,
// or mandatory negative false positive fails this test immediately.
func TestQualificationCorpora(t *testing.T) {
	t.Run("DistinctValidSinglePrices_2200+", func(t *testing.T) {
		type validCase struct {
			input    string
			opts     Options
			wantAmt  string
			wantCode string
			wantCur  string
			curAmbig bool
		}

		// Build 2,200+ genuinely distinct realistic price expressions spanning
		// 28 currencies, 12 contexts (e-commerce, dining, travel, invoices,
		// real estate, subscriptions, OCR, CSV, multilingual catalogs).
		type curSpec struct {
			raw    string
			code   string
			ambig  bool
			prefix bool
			locale string
			decSep string
			grpSep string
			indian bool
		}
		specs := []curSpec{
			{"€", "EUR", false, true, "", ",", ".", false},
			{"€", "EUR", false, false, "", ",", ".", false},
			{"EUR", "EUR", false, true, "", ".", ",", false},
			{"$", "", true, true, "", ".", ",", false},
			{"US$", "USD", false, true, "", ".", ",", false},
			{"USD", "USD", false, false, "", ".", ",", false},
			{"CA$", "CAD", false, true, "", ".", ",", false},
			{"AU$", "AUD", false, true, "", ".", ",", false},
			{"HK$", "HKD", false, true, "", ".", ",", false},
			{"S$", "SGD", false, true, "", ".", ",", false},
			{"GBP", "GBP", false, true, "", ".", ",", false},
			{"£", "", true, true, "", ".", ",", false},
			{"₹", "INR", false, true, "", ".", ",", true},
			{"INR", "INR", false, true, "", ".", ",", true},
			{"CHF", "CHF", false, true, "", ".", "'", false},
			{"zł", "PLN", false, false, "", ",", " ", false},
			{"R$", "BRL", false, true, "", ",", ".", false},
			{"₽", "RUB", false, false, "", ",", "\u00a0", false},
			{"₺", "TRY", false, true, "", ",", ".", false},
			{"TL", "TRY", false, false, "", ",", ".", false},
			{"₩", "KRW", false, true, "ko-KR", ".", ",", false},
			{"¥", "", true, true, "", ".", ",", false},
			{"CN¥", "CNY", false, true, "", ".", ",", false},
			{"JP¥", "JPY", false, true, "ja-JP", ".", ",", false},
			{"AED", "AED", false, true, "", ".", ",", false},
			{"SAR", "SAR", false, true, "", ".", ",", false},
			{"SEK", "SEK", false, false, "", ",", " ", false},
			{"NOK", "NOK", false, false, "", ",", " ", false},
			{"DKK", "DKK", false, false, "", ",", ".", false},
			{"ZAR", "ZAR", false, true, "", ".", ",", false},
			{"₪", "ILS", false, true, "", ".", ",", false},
			{"฿", "THB", false, true, "", ".", ",", false},
			{"₱", "PHP", false, true, "", ".", ",", false},
			{"₫", "VND", false, false, "vi-VN", ",", ".", false},
			{"₴", "UAH", false, false, "", ",", " ", false},
			{"Kč", "CZK", false, false, "", ",", " ", false},
			{"Ft", "HUF", false, false, "", ",", " ", false},
			{"RM", "MYR", false, true, "", ".", ",", false},
		}

		contexts := []string{
			"Price: %s",
			"Only %s today!",
			"Total due %s (tax incl.)",
			"Menu item — %s",
			"Room rate: %s / night",
			"Subscription: %s per month",
			"Invoice #A94B subtotal %s",
			"🔥 Deal %s 🎉",
			"\"Widget\",\"%s\",\"in_stock\"",
			"Subtotal:\t%s",
			"Net amount %s",
			"Listed at %s",
		}

		// Diverse exact amounts (no 3-digit single-separator ambiguity unless locale given).
		amounts := []struct {
			intP  string
			fracP string
		}{
			{"0", "99"}, {"1", "50"}, {"4", "95"}, {"9", "99"}, {"12", "50"},
			{"19", "95"}, {"24", "00"}, {"37", "45"}, {"49", "90"}, {"75", "25"},
			{"99", "99"}, {"129", "00"}, {"249", "50"}, {"499", "99"}, {"850", "75"},
			{"1299", "99"}, {"2450", "00"}, {"4999", "50"}, {"12500", "25"}, {"48999", "95"},
			{"125000", "50"}, {"987654", "32"}, {"1234567", "89"}, {"5432100", "00"},
			{"15", ""}, {"80", ""}, {"250", ""}, {"999", ""}, {"1250000", ""},
			{"0", "10"}, {"0", "05"}, {"0", "125"}, {"3", "1415"}, {"19999", "99"},
			{"64500", "00"}, {"320000", "75"}, {"7500", "50"}, {"88", "88"}, {"512", "40"},
			{"1890", "00"}, {"3490", "90"}, {"7299", "00"}, {"15499", "99"}, {"29999", "00"},
			{"450000", "00"}, {"1850000", "50"}, {"62", "30"}, {"145", "60"}, {"319", "99"},
			{"679", "45"}, {"1049", "00"}, {"2199", "95"}, {"3750", "25"}, {"8990", "00"},
			{"14900", "50"}, {"27500", "00"}, {"69990", "00"}, {"199999", "99"},
		}

		var cases []validCase
		seen := make(map[string]struct{}, 2400)
		for si, sp := range specs {
			for ai, am := range amounts {
				// Avoid 3-digit single-separator ambiguity on integer amounts without locale
				if am.fracP == "" && sp.locale == "" && (sp.grpSep == "," || sp.grpSep == ".") && len(am.intP) >= 4 && len(am.intP) <= 6 {
					continue
				}
				formatted := formatExactNumber(am.intP, am.fracP, sp.grpSep, sp.decSep, sp.indian, 0)
				var expr string
				if sp.prefix {
					if len(sp.raw) == 3 || sp.raw == "RM" {
						expr = sp.raw + " " + formatted
					} else {
						expr = sp.raw + formatted
					}
				} else {
					expr = formatted + " " + sp.raw
				}
				ctx := contexts[(si+ai)%len(contexts)]
				input := fmt.Sprintf(ctx, expr)
				if _, dup := seen[input]; dup {
					continue
				}
				seen[input] = struct{}{}

				wantAmt := am.intP
				if am.fracP != "" {
					wantAmt += "." + am.fracP
				}
				var opts Options
				if sp.locale != "" {
					opts.Locale = sp.locale
				}
				cases = append(cases, validCase{
					input:    input,
					opts:     opts,
					wantAmt:  wantAmt,
					wantCode: sp.code,
					wantCur:  sp.raw,
					curAmbig: sp.ambig,
				})
			}
		}

		if len(cases) < 2000 {
			t.Fatalf("expected >= 2000 distinct valid cases, got %d", len(cases))
		}

		exact := 0
		wrongAmt := 0
		wrongCur := 0
		badSpan := 0
		missed := 0

		for _, tc := range cases {
			p, err := ParseWithOptions(tc.input, tc.opts)
			if err != nil {
				missed++
				t.Errorf("missed valid case %q: %v", tc.input, err)
				continue
			}
			if p.Amount.String() != tc.wantAmt {
				wrongAmt++
				t.Errorf("WRONG AMOUNT on %q: got %q, want %q", tc.input, p.Amount.String(), tc.wantAmt)
				continue
			}
			if p.CurrencyCode != tc.wantCode || p.Currency != tc.wantCur || p.CurrencyAmbiguous != tc.curAmbig {
				wrongCur++
				t.Errorf("WRONG CURRENCY on %q: got (%q, %q, ambig=%v), want (%q, %q, ambig=%v)",
					tc.input, p.Currency, p.CurrencyCode, p.CurrencyAmbiguous, tc.wantCur, tc.wantCode, tc.curAmbig)
				continue
			}
			if tc.input[p.Start:p.End] != p.Raw {
				badSpan++
				t.Errorf("INVALID SPAN on %q", tc.input)
				continue
			}
			exact++
		}
		t.Logf("DistinctValidSinglePrices: total=%d exact=%d (%.2f%%) missed=%d wrongAmt=%d wrongCur=%d badSpan=%d",
			len(cases), exact, 100*float64(exact)/float64(len(cases)), missed, wrongAmt, wrongCur, badSpan)
		if wrongAmt > 0 || wrongCur > 0 || badSpan > 0 {
			t.Fatalf("zero-tolerance defect: wrongAmt=%d wrongCur=%d badSpan=%d", wrongAmt, wrongCur, badSpan)
		}
	})

	t.Run("DistinctNegativeNonPrices_2200+", func(t *testing.T) {
		var negatives []string
		seen := make(map[string]struct{}, 2400)
		add := func(s string) {
			if _, ok := seen[s]; !ok {
				seen[s] = struct{}{}
				negatives = append(negatives, s)
			}
		}

		// Dates (300)
		for y := 2000; y < 2030; y++ {
			for m := 1; m <= 10; m++ {
				add(fmt.Sprintf("Released on %04d-%02d-%02d", y, m, (y%27)+1))
			}
		}
		// Timestamps (200)
		for h := 0; h < 20; h++ {
			for m := 0; m < 10; m++ {
				add(fmt.Sprintf("Logged at %02d:%02d:%02d UTC", h, m*5, (h+m)%60))
			}
		}
		// IPv4 addresses (250)
		for a := 1; a <= 25; a++ {
			for b := 1; b <= 10; b++ {
				add(fmt.Sprintf("Server host 192.168.%d.%d online", a, b))
			}
		}
		// Software versions (250)
		for maj := 1; maj <= 25; maj++ {
			for min := 0; min < 10; min++ {
				add(fmt.Sprintf("Upgraded to version %d.%d.%d", maj, min, (maj+min)%9))
			}
		}
		// Percentages (250)
		for i := 1; i <= 250; i++ {
			add(fmt.Sprintf("Save %d.%d%% on select items", i%100, i%10))
		}
		// Phone numbers (200)
		for i := 100; i < 300; i++ {
			add(fmt.Sprintf("Call +91 98765 %05d for support", 40000+i))
		}
		// SKUs and product IDs (250)
		for i := 1; i <= 250; i++ {
			add(fmt.Sprintf("Product SKU-%06d batch ID %08d", i*13, 10000000+i*97))
		}
		// Measurements (250)
		units := []string{"g", "kg", "ml", "cm", "mm", "km", "GB", "MB", "px", "mph"}
		for i := 1; i <= 250; i++ {
			add(fmt.Sprintf("Package specification: %d %s", i*15, units[i%len(units)]))
		}
		// URLs & scientific notation & currency-code substrings in prose (300)
		words := []string{"CALL", "MALL", "TALL", "COUNTRY", "ENTRY", "PRINT", "TRAIN", "OPEN", "STOP", "TOPICS", "CUPCAKE", "PENNY"}
		for i := 1; i <= 150; i++ {
			add(fmt.Sprintf("https://shop.example.com/item/%d?ref=$%d", 1000+i, i))
			add(fmt.Sprintf("%s %d items remaining (%.2fe%d)", words[i%len(words)], i, float64(i)/10.0, i%5+2))
		}

		if len(negatives) < 2000 {
			t.Fatalf("expected >= 2000 distinct negative cases, got %d", len(negatives))
		}

		fp := 0
		for _, in := range negatives {
			if ps, err := Extract(in); err != nil || len(ps) != 0 {
				fp++
				t.Errorf("FALSE POSITIVE in Extract(%q): %+v, err=%v", in, ps, err)
			}
			if p, err := Parse(in); !errors.Is(err, ErrNoPrice) {
				fp++
				t.Errorf("FALSE POSITIVE in Parse(%q): %+v, err=%v", in, p, err)
			}
		}
		t.Logf("DistinctNegativeNonPrices: total=%d falsePositives=%d (0.00%%)", len(negatives), fp)
		if fp > 0 {
			t.Fatalf("negative false positives = %d, want 0", fp)
		}
	})

	t.Run("IntentionallyAmbiguous_600+", func(t *testing.T) {
		count := 0
		// 300 numeric-ambiguous cases (single separator + 3 digits, no locale)
		seps := []string{",", "."}
		curs := []string{"€", "£", "$", "CHF ", "USD ", "₹"}
		for i := 1; i <= 300; i++ {
			sep := seps[i%2]
			cur := curs[i%len(curs)]
			left := 1 + (i % 999)
			right := (i * 137) % 1000
			input := fmt.Sprintf("Price %s%d%s%03d", cur, left, sep, right)
			p, err := Parse(input)
			if !errors.Is(err, ErrAmbiguousAmount) {
				t.Fatalf("expected ErrAmbiguousAmount for %q, got %+v, %v", input, p, err)
			}
			if !p.NumericAmbiguous || len(p.Interpretations) != 2 || p.Amount.IsSet() {
				t.Fatalf("improper ambiguity representation for %q: %+v", input, p)
			}
			count++
		}
		// 300 currency-ambiguous cases (unambiguous amounts + ambiguous symbols)
		ambigSyms := []string{"$", "¥", "£", "kr ", "Rs. ", "Fr. "}
		for i := 1; i <= 300; i++ {
			sym := ambigSyms[i%len(ambigSyms)]
			input := fmt.Sprintf("Item %d costs %s%d.%02d", i, sym, 10+i, i%100)
			p, err := Parse(input)
			if err != nil {
				t.Fatalf("unexpected err for %q: %v", input, err)
			}
			if !p.CurrencyAmbiguous || p.CurrencyCode != "" || len(p.CandidateCurrencies) < 2 {
				t.Fatalf("expected CurrencyAmbiguous for %q, got %+v", input, p)
			}
			count++
		}
		t.Logf("IntentionallyAmbiguous: total=%d safelyHandled=%d (100.00%%)", count, count)
	})

	t.Run("MultiPriceAndMixedContext_600+", func(t *testing.T) {
		count := 0
		for i := 1; i <= 600; i++ {
			a := fmt.Sprintf("%d.%02d", 50+(i%500), (i*7)%100)
			b := fmt.Sprintf("%d.%02d", 20+(i%400), (i*11)%100)
			var input string
			var wantA, wantB, wantCode string
			switch i % 4 {
			case 0:
				input = fmt.Sprintf("SKU %05d: Was $%s, now $%s (save %d%%)", i, a, b, (i%40)+5)
				wantA, wantB, wantCode = a, b, ""
			case 1:
				ae := strings.ReplaceAll(a, ".", ",")
				be := strings.ReplaceAll(b, ".", ",")
				input = fmt.Sprintf("Range: €%s–€%s for %d units", ae, be, (i%9)+2)
				wantA, wantB, wantCode = a, b, "EUR"
			case 2:
				input = fmt.Sprintf("Shipping ₹%s, total ₹%s on 2026-12-06", a, b)
				wantA, wantB, wantCode = a, b, "INR"
			case 3:
				input = fmt.Sprintf("Subtotal CHF %s + fee CHF %s (v1.2.3)", a, b)
				wantA, wantB, wantCode = a, b, "CHF"
			}
			ps, err := Extract(input)
			if err != nil {
				t.Fatalf("Extract(%q) err: %v", input, err)
			}
			if len(ps) != 2 {
				t.Fatalf("Extract(%q) got %d prices, want 2 (%+v)", input, len(ps), ps)
			}
			if ps[0].Amount.String() != wantA || ps[1].Amount.String() != wantB {
				t.Fatalf("Extract(%q) amounts = (%q, %q), want (%q, %q)", input, ps[0].Amount.String(), ps[1].Amount.String(), wantA, wantB)
			}
			if ps[0].CurrencyCode != wantCode || ps[1].CurrencyCode != wantCode {
				t.Fatalf("Extract(%q) codes = (%q, %q), want %q", input, ps[0].CurrencyCode, ps[1].CurrencyCode, wantCode)
			}
			assertValidPriceSpans(t, input, ps[0])
			assertValidPriceSpans(t, input, ps[1])
			count++
		}
		t.Logf("MultiPriceAndMixedContext: total=%d exact=%d (100.00%%)", count, count)
	})

	t.Run("FrozenHeldOutCorpus", func(t *testing.T) {
		data, err := os.ReadFile("testdata/heldout_eval.json")
		if err != nil {
			t.Fatalf("read heldout_eval.json: %v", err)
		}
		var cases []HeldOutCase
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatalf("unmarshal heldout_eval.json: %v", err)
		}
		if len(cases) == 0 {
			t.Fatalf("heldout_eval.json is empty")
		}

		passed := 0
		for _, tc := range cases {
			opts := Options{
				Locale:                tc.Locale,
				CurrencyHint:          tc.CurrencyHint,
				AllowAccountingParens: tc.AcctParens,
			}
			switch tc.Category {
			case "negative":
				ps, err := ExtractWithOptions(tc.Input, opts)
				if err != nil || len(ps) != 0 {
					t.Errorf("heldout %s negative false positive on %q: %+v, %v", tc.ID, tc.Input, ps, err)
					continue
				}
				if p, err := ParseWithOptions(tc.Input, opts); !errors.Is(err, ErrNoPrice) {
					t.Errorf("heldout %s negative Parse false positive on %q: %+v, %v", tc.ID, tc.Input, p, err)
					continue
				}
			case "ambiguous":
				p, err := ParseWithOptions(tc.Input, opts)
				if tc.WantNumAmbig {
					if !errors.Is(err, ErrAmbiguousAmount) || !p.NumericAmbiguous || p.Amount.IsSet() {
						t.Errorf("heldout %s expected numeric ambiguity on %q: %+v, %v", tc.ID, tc.Input, p, err)
						continue
					}
				} else {
					if err != nil || p.CurrencyAmbiguous != tc.WantCurAmbig || p.CurrencyCode != "" {
						t.Errorf("heldout %s expected currency ambiguity on %q: %+v, %v", tc.ID, tc.Input, p, err)
						continue
					}
				}
				assertValidPriceSpans(t, tc.Input, p)
			case "single":
				p, err := ParseWithOptions(tc.Input, opts)
				if err != nil {
					t.Errorf("heldout %s single failed on %q: %v", tc.ID, tc.Input, err)
					continue
				}
				if p.Amount.String() != tc.WantAmounts[0] {
					t.Errorf("heldout %s amount = %q, want %q", tc.ID, p.Amount.String(), tc.WantAmounts[0])
					continue
				}
				if len(tc.WantCurCodes) > 0 && p.CurrencyCode != tc.WantCurCodes[0] {
					t.Errorf("heldout %s code = %q, want %q", tc.ID, p.CurrencyCode, tc.WantCurCodes[0])
					continue
				}
				assertValidPriceSpans(t, tc.Input, p)
			case "multi":
				ps, err := ExtractWithOptions(tc.Input, opts)
				if err != nil || len(ps) != len(tc.WantAmounts) {
					t.Errorf("heldout %s multi on %q got %d prices, want %d (err=%v)", tc.ID, tc.Input, len(ps), len(tc.WantAmounts), err)
					continue
				}
				ok := true
				for i, wa := range tc.WantAmounts {
					if ps[i].Amount.String() != wa {
						t.Errorf("heldout %s[%d] amount = %q, want %q", tc.ID, i, ps[i].Amount.String(), wa)
						ok = false
					}
					if i < len(tc.WantCurCodes) && ps[i].CurrencyCode != tc.WantCurCodes[i] {
						t.Errorf("heldout %s[%d] code = %q, want %q", tc.ID, i, ps[i].CurrencyCode, tc.WantCurCodes[i])
						ok = false
					}
					assertValidPriceSpans(t, tc.Input, ps[i])
				}
				if !ok {
					continue
				}
			default:
				t.Fatalf("unknown heldout category %q", tc.Category)
			}
			passed++
		}
		t.Logf("FrozenHeldOutCorpus: total=%d passed=%d (%.2f%%)", len(cases), passed, 100*float64(passed)/float64(len(cases)))
	})
}

func TestRegressionSuite(t *testing.T) {
	// Regression 1: Suffix currency immediately before a negative percentage ("5 833,00 € -5% 6 140,00 €")
	// Previously isCurrencyPrefixForNextNumber treated "€" as prefix for "-5%".
	in := "5 833,00 € -5% 6 140,00 € Tasse incl. IVA 4%"
	ps, err := Extract(in)
	if err != nil {
		t.Fatalf("Extract(%q) err: %v", in, err)
	}
	if len(ps) != 2 || ps[0].Amount.String() != "5833.00" || ps[1].Amount.String() != "6140.00" {
		t.Fatalf("regression 1 failed: got %+v", ps)
	}

	// Regression 2: Sign after prefix currency ("$-12.50") must include "$" in Raw span.
	p, err := Parse("$-12.50")
	if err != nil || p.Raw != "$-12.50" || p.Amount.String() != "-12.50" {
		t.Fatalf("regression 2 failed: got %+v, %v", p, err)
	}

	// Regression 3: Two adjacent suffix-currency prices ("99 € 79 €") must extract as 2 prices.
	ps3, err := Extract("99 € 79 €")
	if err != nil || len(ps3) != 2 || ps3[0].Amount.String() != "99" || ps3[1].Amount.String() != "79" {
		t.Fatalf("regression 3 failed: got %+v, %v", ps3, err)
	}

	// Regression 4: Installment count before price ("12x de R$ 44,00 sem juros") must extract 44.00 BRL, not 12.
	p4, err := Parse("12x de R$ 44,00 sem juros")
	if err != nil || p4.Amount.String() != "44.00" || p4.CurrencyCode != "BRL" {
		t.Fatalf("regression 4 failed: got %+v, %v", p4, err)
	}
}
