package priced

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by Priced functions. Use errors.Is to match them.
var (
	// ErrNoPrice indicates that no monetary expression was found in the input.
	ErrNoPrice = errors.New("priced: no price found")

	// ErrMultiplePrices indicates that Parse found more than one monetary expression.
	// Callers expecting multiple prices should use Extract or ExtractWithOptions.
	ErrMultiplePrices = errors.New("priced: multiple prices found")

	// ErrAmbiguousAmount indicates that multiple materially different numeric
	// interpretations are plausible for the extracted amount.
	ErrAmbiguousAmount = errors.New("priced: ambiguous numeric format")

	// ErrConflictingCurrency indicates that contradictory currency markers
	// appear adjacent to the same monetary amount (for example, "$100 EUR" or "EUR $100").
	ErrConflictingCurrency = errors.New("priced: conflicting currency markers")

	// ErrConflictingOptions indicates that caller-supplied options contradict one another
	// or contradict explicit currency evidence in the input.
	ErrConflictingOptions = errors.New("priced: conflicting options")

	// ErrMalformedNumber indicates that a numeric expression could not be parsed
	// into a valid exact decimal amount.
	ErrMalformedNumber = errors.New("priced: malformed numeric format")

	// ErrInvalidUTF8 indicates that the input string contains invalid UTF-8 sequences.
	ErrInvalidUTF8 = errors.New("priced: invalid UTF-8 input")

	// ErrUnsupportedOption indicates that an option value is not recognized or supported.
	ErrUnsupportedOption = errors.New("priced: unsupported option")

	// ErrLimitExceeded indicates that the input or intermediate state exceeded a
	// configured resource limit.
	ErrLimitExceeded = errors.New("priced: resource limit exceeded")
)

// LimitError provides structured details when a resource limit is exceeded.
type LimitError struct {
	Resource string
	Limit    int
	Actual   int
}

func (e *LimitError) Error() string {
	if e.Actual > 0 {
		return fmt.Sprintf("priced: %s limit exceeded (%d > %d)", e.Resource, e.Actual, e.Limit)
	}
	return fmt.Sprintf("priced: %s limit exceeded (limit %d)", e.Resource, e.Limit)
}

func (e *LimitError) Unwrap() error {
	return ErrLimitExceeded
}

// OptionError provides structured details for invalid or conflicting options.
type OptionError struct {
	Option string
	Reason string
	Err    error
}

func (e *OptionError) Error() string {
	if e.Option != "" {
		return fmt.Sprintf("priced: option %s: %s", e.Option, e.Reason)
	}
	return fmt.Sprintf("priced: %s", e.Reason)
}

func (e *OptionError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrUnsupportedOption
}

// AmbiguousAmountError provides structured details when a single price cannot be
// uniquely resolved because multiple numeric interpretations are plausible.
type AmbiguousAmountError struct {
	Raw             string
	Interpretations []Interpretation
}

func (e *AmbiguousAmountError) Error() string {
	return fmt.Sprintf("priced: ambiguous numeric format (%d plausible interpretations)", len(e.Interpretations))
}

func (e *AmbiguousAmountError) Unwrap() error {
	return ErrAmbiguousAmount
}
