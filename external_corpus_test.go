package priced

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

type externalCase struct {
	ID                  string   `json:"id"`
	Category            string   `json:"category"` // "single", "multi", "ambiguous", "negative", "malformed", "conflict"
	Source              string   `json:"source"`
	SourceURL           string   `json:"source_url"`
	License             string   `json:"license"`
	Input               string   `json:"input"`
	Locale              string   `json:"locale,omitempty"`
	CurrencyHint        string   `json:"currency_hint,omitempty"`
	AcctParens          bool     `json:"accounting_parens,omitempty"`
	WantAmounts         []string `json:"want_amounts,omitempty"`
	WantCurCodes        []string `json:"want_currency_codes,omitempty"`
	WantInterpretations []string `json:"want_interpretations,omitempty"`
	WantCurAmbig        bool     `json:"want_currency_ambiguous,omitempty"`
}

// TestExternalSourcedCorpus evaluates Priced on the independently sourced,
// permissively licensed external real-world corpus (testdata/external_corpus.json).
func TestExternalSourcedCorpus(t *testing.T) {
	data, err := os.ReadFile("testdata/external_corpus.json")
	if err != nil {
		t.Fatalf("read external_corpus.json: %v", err)
	}
	var cases []externalCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("unmarshal external_corpus.json: %v", err)
	}
	if len(cases) < 100 {
		t.Fatalf("expected >= 100 external sourced cases, got %d", len(cases))
	}

	passed := 0
	for _, tc := range cases {
		if tc.Source == "" || tc.SourceURL == "" || tc.License == "" {
			t.Fatalf("%s: missing provenance metadata", tc.ID)
		}
		opts := Options{
			Locale:                tc.Locale,
			CurrencyHint:          tc.CurrencyHint,
			AllowAccountingParens: tc.AcctParens,
		}
		switch tc.Category {
		case "single":
			p, err := ParseWithOptions(tc.Input, opts)
			if err != nil {
				t.Errorf("%s (%s) Parse(%q) err=%v, want %v", tc.ID, tc.Source, tc.Input, err, tc.WantAmounts)
				continue
			}
			if p.Amount.String() != tc.WantAmounts[0] {
				t.Errorf("%s Parse(%q) amount=%q, want %q", tc.ID, tc.Input, p.Amount.String(), tc.WantAmounts[0])
				continue
			}
			if len(tc.WantCurCodes) > 0 && p.CurrencyCode != tc.WantCurCodes[0] {
				t.Errorf("%s Parse(%q) code=%q, want %q", tc.ID, tc.Input, p.CurrencyCode, tc.WantCurCodes[0])
				continue
			}
			if tc.WantCurAmbig && !p.CurrencyAmbiguous {
				t.Errorf("%s Parse(%q) expected CurrencyAmbiguous=true", tc.ID, tc.Input)
				continue
			}
			assertValidPriceSpans(t, tc.Input, p)
			passed++

		case "multi":
			ps, err := ExtractWithOptions(tc.Input, opts)
			if err != nil {
				t.Errorf("%s Extract(%q) err=%v", tc.ID, tc.Input, err)
				continue
			}
			if len(ps) != len(tc.WantAmounts) {
				t.Errorf("%s Extract(%q) len=%d (%+v), want %d (%v)", tc.ID, tc.Input, len(ps), ps, len(tc.WantAmounts), tc.WantAmounts)
				continue
			}
			ok := true
			for i, wantAmt := range tc.WantAmounts {
				if ps[i].Amount.String() != wantAmt {
					t.Errorf("%s[%d] Extract(%q) amount=%q, want %q", tc.ID, i, tc.Input, ps[i].Amount.String(), wantAmt)
					ok = false
				}
				if i < len(tc.WantCurCodes) && ps[i].CurrencyCode != tc.WantCurCodes[i] {
					t.Errorf("%s[%d] Extract(%q) code=%q, want %q", tc.ID, i, tc.Input, ps[i].CurrencyCode, tc.WantCurCodes[i])
					ok = false
				}
				assertValidPriceSpans(t, tc.Input, ps[i])
			}
			if ok {
				passed++
			}

		case "ambiguous":
			p, err := ParseWithOptions(tc.Input, opts)
			if !errors.Is(err, ErrAmbiguousAmount) || !p.NumericAmbiguous || len(p.Interpretations) < 2 {
				t.Errorf("%s Parse(%q) = (%+v, %v), want ErrAmbiguousAmount with >=2 interpretations", tc.ID, tc.Input, p, err)
				continue
			}
			if len(tc.WantInterpretations) > 0 {
				gotSet := make(map[string]bool, len(p.Interpretations))
				for _, interp := range p.Interpretations {
					gotSet[interp.Amount.String()] = true
				}
				allFound := true
				for _, wantInterp := range tc.WantInterpretations {
					if !gotSet[wantInterp] {
						t.Errorf("%s Parse(%q) missing interpretation %q in %+v", tc.ID, tc.Input, wantInterp, p.Interpretations)
						allFound = false
					}
				}
				if !allFound {
					continue
				}
			}
			if tc.WantCurAmbig && !p.CurrencyAmbiguous {
				t.Errorf("%s Parse(%q) expected CurrencyAmbiguous=true", tc.ID, tc.Input)
				continue
			}
			assertValidPriceSpans(t, tc.Input, p)
			passed++

		case "negative":
			ps, err := ExtractWithOptions(tc.Input, opts)
			if err != nil {
				t.Errorf("%s Extract(%q) unexpected err=%v", tc.ID, tc.Input, err)
				continue
			}
			if len(ps) != 0 {
				t.Errorf("%s Extract(%q) false positive: %+v", tc.ID, tc.Input, ps)
				continue
			}
			passed++

		case "malformed":
			if _, err := ParseWithOptions(tc.Input, opts); !errors.Is(err, ErrMalformedNumber) {
				t.Errorf("%s Parse(%q) err=%v, want ErrMalformedNumber", tc.ID, tc.Input, err)
				continue
			}
			passed++

		case "conflict":
			if _, err := ParseWithOptions(tc.Input, opts); !errors.Is(err, ErrConflictingCurrency) {
				t.Errorf("%s Parse(%q) err=%v, want ErrConflictingCurrency", tc.ID, tc.Input, err)
				continue
			}
			passed++

		default:
			t.Fatalf("%s: unknown category %q", tc.ID, tc.Category)
		}
	}
	t.Logf("ExternalSourcedCorpus: %d/%d passed (%.2f%%)", passed, len(cases), 100.0*float64(passed)/float64(len(cases)))
}
