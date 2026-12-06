package priced

import (
	"slices"
	"testing"
)

func TestCurrencyLookupAndBoundaries(t *testing.T) {
	// Unambiguous symbols
	for _, tc := range []struct {
		text string
		pos  int
		raw  string
		code string
	}{
		{"€100", 0, "€", "EUR"},
		{"₹1,25,000", 0, "₹", "INR"},
		{"R$ 50", 0, "R$", "BRL"},
		{"US$ 99", 0, "US$", "USD"},
		{"CA$50", 0, "CA$", "CAD"},
		{"HK$120", 0, "HK$", "HKD"},
		{"100 zł", 4, "zł", "PLN"},
		{"CHF 1'250", 0, "CHF", "CHF"},
		{"USD100", 0, "USD", "USD"},
		{"100USD", 3, "USD", "USD"},
	} {
		m, ok := matchCurrencyAt(tc.text, tc.pos, DefaultMaxCurrencyLen)
		if !ok {
			t.Fatalf("matchCurrencyAt(%q, %d) failed", tc.text, tc.pos)
		}
		if m.raw != tc.raw {
			t.Errorf("matchCurrencyAt(%q, %d) raw = %q, want %q", tc.text, tc.pos, m.raw, tc.raw)
		}
		if len(m.def.codes) != 1 || m.def.codes[0] != tc.code {
			t.Errorf("matchCurrencyAt(%q, %d) codes = %v, want [%s]", tc.text, tc.pos, m.def.codes, tc.code)
		}
	}

	// Ambiguous symbols must NOT resolve to a single ISO code
	for _, sym := range []string{"$", "¥", "£", "kr", "Rs."} {
		codes, ok := LookupCurrencySymbol(sym)
		if !ok {
			t.Fatalf("LookupCurrencySymbol(%q) = not found", sym)
		}
		if len(codes) < 2 {
			t.Errorf("LookupCurrencySymbol(%q) = %v, expected >= 2 candidates", sym, codes)
		}
	}

	// Lexical boundary rejections (must not match substrings inside words)
	for _, tc := range []struct {
		text string
		pos  int
	}{
		{"CALL 100", 1},    // ALL inside CALL
		{"COUNTRY 100", 4}, // TRY inside COUNTRY
		{"PRINT 100", 2},   // INR not even there, check TRAIN
		{"MALL 100", 1},    // ALL inside MALL
		{"try 100", 0},     // lowercase try
		{"all 50", 0},      // lowercase all
		{"USDollar", 0},    // USD followed by letter
		{"xUSD 10", 1},     // USD preceded by letter
	} {
		if m, ok := matchCurrencyAt(tc.text, tc.pos, DefaultMaxCurrencyLen); ok {
			t.Errorf("matchCurrencyAt(%q, %d) unexpectedly matched %q", tc.text, tc.pos, m.raw)
		}
	}

	// SupportedCurrencyCodes sanity
	all := SupportedCurrencyCodes()
	if len(all) < 150 {
		t.Errorf("expected at least 150 active ISO 4217 codes, got %d", len(all))
	}
	if !slices.IsSorted(all) {
		t.Errorf("SupportedCurrencyCodes() must be sorted")
	}
	if !IsSupportedCurrencyCode("USD") || !IsSupportedCurrencyCode("INR") || IsSupportedCurrencyCode("XXX") {
		t.Errorf("IsSupportedCurrencyCode check failed")
	}
}
