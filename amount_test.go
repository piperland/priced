package priced

import (
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"testing"
)

func TestParseAmount(t *testing.T) {
	tests := []struct {
		in       string
		wantStr  string
		wantNeg  bool
		wantSign int
		wantScl  int
		wantInt  string
		wantFrac string
		wantZero bool
	}{
		{"0", "0", false, 0, 0, "0", "", true},
		{"-0", "0", false, 0, 0, "0", "", true},
		{"-0.00", "0.00", false, 0, 2, "0", "00", true},
		{"+0.000", "0.000", false, 0, 3, "0", "000", true},
		{"0.10", "0.10", false, 1, 2, "0", "10", false},
		{".75", "0.75", false, 1, 2, "0", "75", false},
		{"-.75", "-0.75", true, -1, 2, "0", "75", false},
		{"007.50", "7.50", false, 1, 2, "7", "50", false},
		{"12.50", "12.50", false, 1, 2, "12", "50", false},
		{"-12.50", "-12.50", true, -1, 2, "12", "50", false},
		{"+20", "20", false, 1, 0, "20", "", false},
		{
			"12345678901234567890.123456789",
			"12345678901234567890.123456789",
			false, 1, 9,
			"12345678901234567890", "123456789", false,
		},
		{
			"999999999999999999999999.99",
			"999999999999999999999999.99",
			false, 1, 2,
			"999999999999999999999999", "99", false,
		},
	}

	for _, tc := range tests {
		got, err := ParseAmount(tc.in)
		if err != nil {
			t.Fatalf("ParseAmount(%q) unexpected error: %v", tc.in, err)
		}
		if !got.IsSet() {
			t.Fatalf("ParseAmount(%q).IsSet() = false, want true", tc.in)
		}
		if got.String() != tc.wantStr {
			t.Errorf("ParseAmount(%q).String() = %q, want %q", tc.in, got.String(), tc.wantStr)
		}
		if got.IsNegative() != tc.wantNeg {
			t.Errorf("ParseAmount(%q).IsNegative() = %v, want %v", tc.in, got.IsNegative(), tc.wantNeg)
		}
		if got.Sign() != tc.wantSign {
			t.Errorf("ParseAmount(%q).Sign() = %d, want %d", tc.in, got.Sign(), tc.wantSign)
		}
		if got.Scale() != tc.wantScl {
			t.Errorf("ParseAmount(%q).Scale() = %d, want %d", tc.in, got.Scale(), tc.wantScl)
		}
		if got.IntegerPart() != tc.wantInt {
			t.Errorf("ParseAmount(%q).IntegerPart() = %q, want %q", tc.in, got.IntegerPart(), tc.wantInt)
		}
		if got.FractionalPart() != tc.wantFrac {
			t.Errorf("ParseAmount(%q).FractionalPart() = %q, want %q", tc.in, got.FractionalPart(), tc.wantFrac)
		}
		if got.IsZero() != tc.wantZero {
			t.Errorf("ParseAmount(%q).IsZero() = %v, want %v", tc.in, got.IsZero(), tc.wantZero)
		}
	}
}

func TestParseAmountInvalid(t *testing.T) {
	invalids := []string{"", "-", "+", ".", "-.", "12.", "1.2.3", "1,234", "abc", "12e3", " 12"}
	for _, in := range invalids {
		_, err := ParseAmount(in)
		if !errors.Is(err, ErrMalformedNumber) {
			t.Errorf("ParseAmount(%q) err = %v, want ErrMalformedNumber", in, err)
		}
	}

	// Digit and scale limits
	tooManyDigits := strings.Repeat("9", DefaultMaxDigits+1)
	if _, err := ParseAmount(tooManyDigits); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("too many digits err = %v, want ErrLimitExceeded", err)
	}
	tooManyScale := "1." + strings.Repeat("1", DefaultMaxScale+1)
	if _, err := ParseAmount(tooManyScale); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("too many scale err = %v, want ErrLimitExceeded", err)
	}
}

func TestAmountComparisonAndConversions(t *testing.T) {
	a, _ := ParseAmount("12.50")
	b, _ := ParseAmount("12.5")
	c, _ := ParseAmount("-12.50")
	z, _ := ParseAmount("0.00")
	var unset Amount

	if !a.Equal(b) {
		t.Errorf("12.50 should Equal 12.5")
	}
	if a.ExactEqual(b) {
		t.Errorf("12.50 should not ExactEqual 12.5")
	}
	if a.Cmp(c) <= 0 || c.Cmp(a) >= 0 {
		t.Errorf("12.50 vs -12.50 Cmp failed")
	}
	if unset.Cmp(c) >= 0 || c.Cmp(unset) <= 0 {
		t.Errorf("unset should sort before set amounts")
	}
	if !z.IsZero() || z.Sign() != 0 {
		t.Errorf("0.00 should be zero")
	}

	// BigRat exactness
	bigVal, _ := ParseAmount("12345678901234567890.123456789")
	rat := bigVal.BigRat()
	wantRat, _ := new(big.Rat).SetString("12345678901234567890.123456789")
	if rat == nil || rat.Cmp(wantRat) != 0 {
		t.Errorf("BigRat mismatch: got %v, want %v", rat, wantRat)
	}

	// Int64
	iv, _ := ParseAmount("42.00")
	n, err := iv.Int64()
	if err != nil || n != 42 {
		t.Errorf("Int64(42.00) = %d, %v; want 42, nil", n, err)
	}
	if _, err := a.Int64(); err == nil {
		t.Errorf("Int64(12.50) expected error")
	}

	// Float64
	f, err := a.Float64()
	if err != nil || f != 12.5 {
		t.Errorf("Float64(12.50) = %v, %v; want 12.5, nil", f, err)
	}
}

func TestAmountJSONAndText(t *testing.T) {
	orig, _ := ParseAmount("12345678901234567890.123456789")
	data, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	if string(data) != `"12345678901234567890.123456789"` {
		t.Fatalf("MarshalJSON = %s", string(data))
	}
	var roundTrip Amount
	if err := json.Unmarshal(data, &roundTrip); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	if !orig.ExactEqual(roundTrip) {
		t.Fatalf("JSON round-trip mismatch: %v != %v", roundTrip, orig)
	}

	var unset Amount
	nullData, err := json.Marshal(unset)
	if err != nil || string(nullData) != "null" {
		t.Fatalf("unset MarshalJSON = %s, %v; want null", string(nullData), err)
	}
	if err := json.Unmarshal([]byte("null"), &roundTrip); err != nil || roundTrip.IsSet() {
		t.Fatalf("UnmarshalJSON(null) = %v, %v; want unset", roundTrip, err)
	}

	txt, err := orig.MarshalText()
	if err != nil || string(txt) != orig.String() {
		t.Fatalf("MarshalText = %q, %v", string(txt), err)
	}
	var fromTxt Amount
	if err := fromTxt.UnmarshalText(txt); err != nil || !orig.ExactEqual(fromTxt) {
		t.Fatalf("UnmarshalText = %v, %v", fromTxt, err)
	}
}
