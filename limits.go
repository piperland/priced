package priced

// Default resource limits enforced across all public entrypoints.
const (
	DefaultMaxInputBytes  = 1 << 20 // 1 MiB
	DefaultMaxCandidates  = 1024
	DefaultMaxResults     = 256
	DefaultMaxDigits      = 64
	DefaultMaxScale       = 32
	DefaultMaxCurrencyLen = 16
	DefaultMaxDiagnostics = 64
)

// Limits configures upper bounds on input size, numeric precision, and
// extraction work to protect callers processing untrusted text.
// Zero-valued fields fall back to the corresponding DefaultMax* constants.
// Negative values are rejected with ErrUnsupportedOption.
type Limits struct {
	MaxInputBytes  int
	MaxCandidates  int
	MaxResults     int
	MaxDigits      int
	MaxScale       int
	MaxCurrencyLen int
	MaxDiagnostics int
}

func (l Limits) normalized() (Limits, error) {
	check := func(name string, val, def int) (int, error) {
		if val < 0 {
			return 0, &OptionError{Option: "Limits." + name, Reason: "must be non-negative", Err: ErrUnsupportedOption}
		}
		if val == 0 {
			return def, nil
		}
		return val, nil
	}

	var out Limits
	var err error
	if out.MaxInputBytes, err = check("MaxInputBytes", l.MaxInputBytes, DefaultMaxInputBytes); err != nil {
		return Limits{}, err
	}
	if out.MaxCandidates, err = check("MaxCandidates", l.MaxCandidates, DefaultMaxCandidates); err != nil {
		return Limits{}, err
	}
	if out.MaxResults, err = check("MaxResults", l.MaxResults, DefaultMaxResults); err != nil {
		return Limits{}, err
	}
	if out.MaxDigits, err = check("MaxDigits", l.MaxDigits, DefaultMaxDigits); err != nil {
		return Limits{}, err
	}
	if out.MaxScale, err = check("MaxScale", l.MaxScale, DefaultMaxScale); err != nil {
		return Limits{}, err
	}
	if out.MaxCurrencyLen, err = check("MaxCurrencyLen", l.MaxCurrencyLen, DefaultMaxCurrencyLen); err != nil {
		return Limits{}, err
	}
	if out.MaxDiagnostics, err = check("MaxDiagnostics", l.MaxDiagnostics, DefaultMaxDiagnostics); err != nil {
		return Limits{}, err
	}
	return out, nil
}
