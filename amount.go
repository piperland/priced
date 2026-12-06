package priced

import (
	"encoding/json"
	"errors"
	"math/big"
	"strconv"
	"strings"
)

// Amount is an immutable exact decimal representation of a monetary value.
//
// Amount never uses binary floating-point internally. It stores a canonical
// normalized decimal string ("[-]integer[.fraction]") and preserves meaningful
// fractional scale (for example, "12.50" retains scale 2).
//
// Negative zero (e.g. "-0" or "-0.00") is normalized to non-negative zero
// while preserving fractional scale ("0" or "0.00").
//
// The zero value of Amount represents an unset amount (IsSet() == false),
// which is used when a candidate price is numerically ambiguous.
type Amount struct {
	raw   string
	neg   bool
	scale int
}

// ParseAmount parses a canonical decimal string (optional leading '+' or '-',
// ASCII digits, optional single '.' decimal point) into an exact Amount.
//
// ParseAmount enforces the default MaxDigits and MaxScale resource limits.
func ParseAmount(s string) (Amount, error) {
	return parseAmountWithLimits(s, DefaultMaxDigits, DefaultMaxScale)
}

func parseAmountWithLimits(s string, maxDigits, maxScale int) (Amount, error) {
	if s == "" {
		return Amount{}, ErrMalformedNumber
	}

	neg := false
	i := 0
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i >= len(s) {
		return Amount{}, ErrMalformedNumber
	}

	dotIdx := -1
	digits := 0
	for j := i; j < len(s); j++ {
		c := s[j]
		if c >= '0' && c <= '9' {
			digits++
			continue
		}
		if c == '.' {
			if dotIdx >= 0 {
				return Amount{}, ErrMalformedNumber
			}
			dotIdx = j
			continue
		}
		return Amount{}, ErrMalformedNumber
	}

	if digits == 0 {
		return Amount{}, ErrMalformedNumber
	}
	if maxDigits > 0 && digits > maxDigits {
		return Amount{}, &LimitError{Resource: "digits", Limit: maxDigits, Actual: digits}
	}

	var intPart, fracPart string
	if dotIdx < 0 {
		intPart = s[i:]
	} else {
		intPart = s[i:dotIdx]
		fracPart = s[dotIdx+1:]
		if len(fracPart) == 0 {
			return Amount{}, ErrMalformedNumber
		}
	}

	if maxScale > 0 && len(fracPart) > maxScale {
		return Amount{}, &LimitError{Resource: "scale", Limit: maxScale, Actual: len(fracPart)}
	}

	return newAmountNormalized(neg, intPart, fracPart), nil
}

// newAmountNormalized builds an Amount from already-validated ASCII digit parts.
func newAmountNormalized(neg bool, intPart, fracPart string) Amount {
	// Strip leading zeros from integer part, leaving at least one "0".
	intTrimmed := strings.TrimLeft(intPart, "0")
	if intTrimmed == "" {
		intTrimmed = "0"
	}

	// Check if all digits are zero to normalize negative zero to positive zero.
	allZero := intTrimmed == "0"
	if allZero && fracPart != "" {
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] != '0' {
				allZero = false
				break
			}
		}
	}
	if allZero {
		neg = false
	}

	scale := len(fracPart)
	var b strings.Builder
	extra := 0
	if neg {
		extra++
	}
	if scale > 0 {
		extra++
	}
	b.Grow(len(intTrimmed) + scale + extra)
	if neg {
		b.WriteByte('-')
	}
	b.WriteString(intTrimmed)
	if scale > 0 {
		b.WriteByte('.')
		b.WriteString(fracPart)
	}

	return Amount{
		raw:   b.String(),
		neg:   neg,
		scale: scale,
	}
}

// IsSet reports whether the Amount holds a valid decimal value.
func (a Amount) IsSet() bool {
	return a.raw != ""
}

// String returns the canonical normalized decimal string (e.g. "1299.99", "-12.50").
// Returns "" for the unset zero value.
func (a Amount) String() string {
	return a.raw
}

// IsNegative reports whether the amount is strictly less than zero.
func (a Amount) IsNegative() bool {
	return a.neg
}

// IsZero reports whether the amount is set and numerically equal to zero.
func (a Amount) IsZero() bool {
	if a.raw == "" {
		return false
	}
	if a.neg {
		return false
	}
	for i := 0; i < len(a.raw); i++ {
		c := a.raw[i]
		if c != '0' && c != '.' {
			return false
		}
	}
	return true
}

// Sign returns -1 if a < 0, 0 if a == 0 (or unset), and +1 if a > 0.
func (a Amount) Sign() int {
	if a.raw == "" || a.IsZero() {
		return 0
	}
	if a.neg {
		return -1
	}
	return 1
}

// Scale returns the number of preserved fractional digits.
func (a Amount) Scale() int {
	return a.scale
}

// IntegerPart returns the unsigned integer digits without leading zeros (or "0").
// Returns "" if the Amount is unset.
func (a Amount) IntegerPart() string {
	if a.raw == "" {
		return ""
	}
	s := a.raw
	if a.neg {
		s = s[1:]
	}
	if a.scale == 0 {
		return s
	}
	return s[:len(s)-a.scale-1]
}

// FractionalPart returns the fractional digits (preserving trailing zeros),
// or "" if Scale() == 0 or the Amount is unset.
func (a Amount) FractionalPart() string {
	if a.raw == "" || a.scale == 0 {
		return ""
	}
	return a.raw[len(a.raw)-a.scale:]
}

// Cmp compares two set Amounts numerically without using floating-point.
// It returns -1 if a < other, 0 if a == other, and +1 if a > other.
// Unset amounts sort before any set amount; two unset amounts compare equal.
func (a Amount) Cmp(other Amount) int {
	if !a.IsSet() && !other.IsSet() {
		return 0
	}
	if !a.IsSet() {
		return -1
	}
	if !other.IsSet() {
		return 1
	}

	sa := a.Sign()
	sb := other.Sign()
	if sa < sb {
		return -1
	}
	if sa > sb {
		return 1
	}
	if sa == 0 {
		return 0
	}

	cmpMag := cmpMagnitude(a, other)
	if sa < 0 {
		return -cmpMag
	}
	return cmpMag
}

func cmpMagnitude(a, b Amount) int {
	ai := a.IntegerPart()
	bi := b.IntegerPart()
	if len(ai) != len(bi) {
		if len(ai) < len(bi) {
			return -1
		}
		return 1
	}
	if ai != bi {
		if ai < bi {
			return -1
		}
		return 1
	}

	af := a.FractionalPart()
	bf := b.FractionalPart()
	maxLen := len(af)
	if len(bf) > maxLen {
		maxLen = len(bf)
	}
	for i := 0; i < maxLen; i++ {
		var ca, cb byte = '0', '0'
		if i < len(af) {
			ca = af[i]
		}
		if i < len(bf) {
			cb = bf[i]
		}
		if ca != cb {
			if ca < cb {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Equal reports whether a and other are numerically equal (for example,
// 12.50 and 12.5 are numerically equal).
func (a Amount) Equal(other Amount) bool {
	if a.IsSet() != other.IsSet() {
		return false
	}
	return a.Cmp(other) == 0
}

// ExactEqual reports whether a and other have identical canonical representation
// including preserved fractional scale (for example, 12.50 != 12.5).
func (a Amount) ExactEqual(other Amount) bool {
	return a.raw == other.raw && a.neg == other.neg && a.scale == other.scale
}

// BigRat returns an exact *big.Rat representation of the amount, or nil if unset.
func (a Amount) BigRat() *big.Rat {
	if !a.IsSet() {
		return nil
	}
	r, ok := new(big.Rat).SetString(a.raw)
	if !ok {
		return nil
	}
	return r
}

// Int64 returns the exact int64 value if the amount has no non-zero fractional
// digits and fits within int64 bounds. Otherwise it returns an error.
func (a Amount) Int64() (int64, error) {
	if !a.IsSet() {
		return 0, ErrMalformedNumber
	}
	frac := a.FractionalPart()
	for i := 0; i < len(frac); i++ {
		if frac[i] != '0' {
			return 0, errors.New("priced: amount has non-zero fractional part")
		}
	}
	s := a.IntegerPart()
	if a.neg {
		s = "-" + s
	}
	return strconv.ParseInt(s, 10, 64)
}

// Float64 converts the amount to a float64. Because binary floating-point
// cannot represent most decimal fractions exactly, this helper is inherently
// lossy and is provided only for callers interfacing with float-based APIs.
func (a Amount) Float64() (float64, error) {
	if !a.IsSet() {
		return 0, ErrMalformedNumber
	}
	return strconv.ParseFloat(a.raw, 64)
}

// MarshalText encodes the Amount as its canonical UTF-8 decimal string.
func (a Amount) MarshalText() ([]byte, error) {
	return []byte(a.raw), nil
}

// UnmarshalText decodes a canonical decimal string into an Amount.
func (a *Amount) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*a = Amount{}
		return nil
	}
	parsed, err := ParseAmount(string(text))
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

// MarshalJSON encodes the Amount as a JSON string (e.g. "1299.99") to avoid
// IEEE-754 precision loss, or JSON null if the Amount is unset.
func (a Amount) MarshalJSON() ([]byte, error) {
	if !a.IsSet() {
		return []byte("null"), nil
	}
	return json.Marshal(a.raw)
}

// UnmarshalJSON decodes a JSON string or JSON null into an Amount.
func (a *Amount) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" {
		*a = Amount{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return ErrMalformedNumber
	}
	if s == "" {
		*a = Amount{}
		return nil
	}
	parsed, err := ParseAmount(s)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}
