package priced

import (
	"errors"
	"strings"
	"testing"
)

func TestTypedErrorFormattingAndIsResolved(t *testing.T) {
	le1 := &LimitError{Resource: "digits", Limit: 64, Actual: 70}
	if !strings.Contains(le1.Error(), "70 > 64") || !errors.Is(le1, ErrLimitExceeded) {
		t.Errorf("LimitError formatting failed: %s", le1.Error())
	}
	le2 := &LimitError{Resource: "candidates", Limit: 10}
	if !strings.Contains(le2.Error(), "limit 10") {
		t.Errorf("LimitError zero-actual formatting failed: %s", le2.Error())
	}

	oe1 := &OptionError{Option: "Locale", Reason: "unsupported", Err: ErrUnsupportedOption}
	if !strings.Contains(oe1.Error(), "Locale") || !errors.Is(oe1, ErrUnsupportedOption) {
		t.Errorf("OptionError formatting failed: %s", oe1.Error())
	}
	oe2 := &OptionError{Reason: "bad option"}
	if !strings.Contains(oe2.Error(), "bad option") || !errors.Is(oe2, ErrUnsupportedOption) {
		t.Errorf("OptionError default unwrap failed: %s", oe2.Error())
	}

	ae := &AmbiguousAmountError{Raw: "$1,234", Interpretations: []Interpretation{{Pattern: "decimal"}, {Pattern: "western_grouping"}}}
	if !strings.Contains(ae.Error(), "2 plausible") || !errors.Is(ae, ErrAmbiguousAmount) {
		t.Errorf("AmbiguousAmountError formatting failed: %s", ae.Error())
	}

	pOK, err := Parse("€12.50")
	if err != nil || !pOK.IsResolved() {
		t.Errorf("expected IsResolved()=true for €12.50")
	}
	pAmb, err := Parse("$1,234")
	if !errors.Is(err, ErrAmbiguousAmount) || pAmb.IsResolved() {
		t.Errorf("expected IsResolved()=false for $1,234")
	}
}

func TestOptionsEdgeCasesAndStandalone(t *testing.T) {
	// Unsupported options
	badOpts := []Options{
		{HeuristicMode: HeuristicMode(99)},
		{DecimalSeparator: ".."},
		{DecimalSeparator: "x"},
		{GroupingSeparator: ",,"},
		{GroupingSeparator: "٫"},
		{Locale: "en-US", GroupingSeparator: "."},
		{CurrencyHint: strings.Repeat("A", DefaultMaxCurrencyLen+1)},
	}
	for _, o := range badOpts {
		if _, err := ParseWithOptions("$10", o); err == nil {
			t.Errorf("expected error for invalid options %+v", o)
		}
		if _, err := ExtractDetailed("$10", o); err == nil {
			t.Errorf("ExtractDetailed expected error for invalid options %+v", o)
		}
	}

	// GroupingSeparator explicit disambiguation
	p, err := ParseWithOptions("$1,234", Options{GroupingSeparator: ","})
	if err != nil || p.Amount.String() != "1234" {
		t.Errorf("GroupingSeparator=, on $1,234 got %+v, %v", p, err)
	}
	p, err = ParseWithOptions("$1.234", Options{GroupingSeparator: ","})
	if err != nil || p.Amount.String() != "1.234" {
		t.Errorf("GroupingSeparator=, on $1.234 got %+v, %v", p, err)
	}

	// StrictFormatting with mismatched space/apostrophe grouping
	if _, err := ParseWithOptions("CHF 1 250", Options{Locale: "de-CH", StrictFormatting: true}); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("StrictFormatting expected ErrNoPrice on space grouping with de-CH, got %v", err)
	}

	// CurrencyHint with symbol and ISO code on standalone currencyless input
	p, err = ParseWithOptions("  ( 125.50 )  ", Options{AllowAccountingParens: true, CurrencyHint: "USD"})
	if err != nil || p.Amount.String() != "-125.50" || p.CurrencyCode != "USD" {
		t.Errorf("standalone accounting parens got %+v, %v", p, err)
	}
	p, err = ParseWithOptions(" -42.50 ", Options{CurrencyHint: "$"})
	if err != nil || p.Amount.String() != "-42.50" || !p.CurrencyAmbiguous || p.Currency != "" || !p.CurrencyFromHint {
		t.Errorf("standalone negative with $ hint got %+v, %v", p, err)
	}
	p, err = ParseWithOptions(" +18.25 ", Options{})
	if err != nil || p.Amount.String() != "18.25" {
		t.Errorf("standalone positive got %+v, %v", p, err)
	}
	if _, err := Parse(" 1,234 "); !errors.Is(err, ErrAmbiguousAmount) {
		t.Errorf("standalone ambiguous expected ErrAmbiguousAmount, got %v", err)
	}

	// Leading decimal with sign: "$-.75" and "-.75"
	p, err = Parse("$-.75")
	if err != nil || p.Amount.String() != "-0.75" || p.Raw != "$-.75" {
		t.Errorf("Parse($-.75) got %+v, %v", p, err)
	}
	p, err = Parse("-.75")
	if err != nil || p.Amount.String() != "-0.75" {
		t.Errorf("Parse(-.75) got %+v, %v", p, err)
	}

	// AllowCurrencyless extraction rejects units and phone numbers, keeps plain numbers
	res, err := ExtractDetailed("Item weight 500 g, call +91 98765 43210, price 49.99", Options{AllowCurrencyless: true})
	if err != nil {
		t.Fatalf("ExtractDetailed currencyless err: %v", err)
	}
	if len(res.Prices) != 1 || res.Prices[0].Amount.String() != "49.99" {
		t.Errorf("AllowCurrencyless extracted %+v, want [49.99]", res.Prices)
	}
	if len(res.Diagnostics) == 0 {
		t.Errorf("expected diagnostics for rejected non-price tokens")
	}

	// Unclosed accounting paren falls back cleanly to positive price
	p, err = ParseWithOptions("($49.99 without closing paren", Options{AllowAccountingParens: true})
	if err != nil || p.Amount.String() != "49.99" || p.Negative {
		t.Errorf("unclosed paren got %+v, %v", p, err)
	}

	// Combo prefix currency "USD $120.00"
	p, err = Parse("Total: USD $120.00")
	if err != nil || p.Amount.String() != "120.00" || p.CurrencyCode != "USD" || p.CurrencyAmbiguous {
		t.Errorf("USD $120.00 got %+v, %v", p, err)
	}

	// Locale region fallback (e.g. "fr-CA" or "es-US")
	p, err = ParseWithOptions("$1,234", Options{Locale: "es-US"})
	if err != nil || p.CurrencyCode != "USD" {
		t.Errorf("Locale es-US fallback got %+v, %v", p, err)
	}
}

func TestAmountEdgeMethods(t *testing.T) {
	var unset Amount
	if unset.BigRat() != nil || unset.IsZero() || unset.IntegerPart() != "" || unset.FractionalPart() != "" || unset.Sign() != 0 {
		t.Errorf("unset Amount methods returned unexpected values")
	}
	if _, err := unset.Int64(); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("unset.Int64() err = %v", err)
	}
	if _, err := unset.Float64(); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("unset.Float64() err = %v", err)
	}
	var a Amount
	if err := a.UnmarshalText(nil); err != nil || a.IsSet() {
		t.Errorf("UnmarshalText(nil) = %v, %v", a, err)
	}
	if err := a.UnmarshalText([]byte("bad")); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("UnmarshalText(bad) err = %v", err)
	}
	if err := a.UnmarshalJSON([]byte(`""`)); err != nil || a.IsSet() {
		t.Errorf("UnmarshalJSON empty string = %v, %v", a, err)
	}
	if err := a.UnmarshalJSON([]byte(`123`)); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("UnmarshalJSON raw number err = %v", err)
	}
	if err := a.UnmarshalJSON([]byte(`"bad"`)); !errors.Is(err, ErrMalformedNumber) {
		t.Errorf("UnmarshalJSON bad string err = %v", err)
	}
	x, _ := ParseAmount("10.05")
	y, _ := ParseAmount("10.1")
	z, _ := ParseAmount("99")
	if x.Cmp(y) >= 0 || y.Cmp(x) <= 0 || y.Cmp(z) >= 0 || z.Cmp(y) <= 0 {
		t.Errorf("Amount.Cmp ordering failed")
	}
	if unset.Equal(x) || x.Equal(unset) {
		t.Errorf("unset should not Equal set amount")
	}
}
