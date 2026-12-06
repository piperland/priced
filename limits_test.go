package priced

import (
	"errors"
	"strings"
	"testing"
)

func TestResourceLimitsAndAdversarialInputs(t *testing.T) {
	// 1. MaxInputBytes enforced across all public entrypoints
	bigInput := "$" + strings.Repeat("a", 200)
	opts := Options{Limits: Limits{MaxInputBytes: 100}}
	if _, err := ParseWithOptions(bigInput, opts); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("ParseWithOptions MaxInputBytes err = %v, want ErrLimitExceeded", err)
	}
	if _, err := ExtractWithOptions(bigInput, opts); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("ExtractWithOptions MaxInputBytes err = %v, want ErrLimitExceeded", err)
	}
	if _, err := ExtractDetailed(bigInput, opts); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("ExtractDetailed MaxInputBytes err = %v, want ErrLimitExceeded", err)
	}

	// 2. MaxDigits enforced
	longNum := "$" + strings.Repeat("9", DefaultMaxDigits+10)
	if _, err := Parse(longNum); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("Parse MaxDigits err = %v, want ErrLimitExceeded", err)
	}
	if _, err := Extract(longNum); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("Extract MaxDigits err = %v, want ErrLimitExceeded", err)
	}

	// 3. MaxScale enforced
	longScale := "$1." + strings.Repeat("5", DefaultMaxScale+5)
	if _, err := Parse(longScale); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("Parse MaxScale err = %v, want ErrLimitExceeded", err)
	}

	// 4. MaxResults enforced
	manyPrices := strings.Repeat("$1.00 ", 15)
	if _, err := ExtractWithOptions(manyPrices, Options{Limits: Limits{MaxResults: 10}}); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("MaxResults err = %v, want ErrLimitExceeded", err)
	}

	// 5. MaxCandidates enforced
	manyNums := strings.Repeat("12 ", 20)
	if _, err := ExtractWithOptions(manyNums, Options{Limits: Limits{MaxCandidates: 10}}); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("MaxCandidates err = %v, want ErrLimitExceeded", err)
	}

	// 6. Negative limits rejected with ErrUnsupportedOption
	negLimits := []Limits{
		{MaxInputBytes: -1},
		{MaxCandidates: -1},
		{MaxResults: -1},
		{MaxDigits: -1},
		{MaxScale: -1},
		{MaxCurrencyLen: -1},
		{MaxDiagnostics: -1},
	}
	for _, lim := range negLimits {
		if _, err := ParseWithOptions("$10", Options{Limits: lim}); !errors.Is(err, ErrUnsupportedOption) {
			t.Errorf("negative limit %+v err = %v, want ErrUnsupportedOption", lim, err)
		}
	}

	// 7. Invalid UTF-8 rejected across all entrypoints
	invalidUTF8 := "$10\xff\xfe.00"
	if _, err := Parse(invalidUTF8); !errors.Is(err, ErrInvalidUTF8) {
		t.Errorf("Parse invalid UTF-8 err = %v, want ErrInvalidUTF8", err)
	}
	if _, err := Extract(invalidUTF8); !errors.Is(err, ErrInvalidUTF8) {
		t.Errorf("Extract invalid UTF-8 err = %v, want ErrInvalidUTF8", err)
	}

	// 8. Pathological inputs never panic and stay bounded
	pathological := []string{
		strings.Repeat("$", 5000),
		strings.Repeat(".,.,.,", 2000),
		"$" + strings.Repeat("1,", 1000) + "000",
		"€" + strings.Repeat("(", 1000) + "10" + strings.Repeat(")", 1000),
		"\x00\x00$12.34\x00\x00",
		string([]byte{0, 1, 2, 3, '$', '9', '.', '9', '9', 0}),
	}
	for _, in := range pathological {
		_, _ = Parse(in)
		_, _ = Extract(in)
		_, _ = ExtractWithOptions(in, Options{AllowAccountingParens: true, AllowCurrencyless: true})
	}
}
