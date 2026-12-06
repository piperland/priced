package priced

// Span represents a half-open [Start, End) zero-based UTF-8 byte offset range
// within the original input string.
//
// For any non-empty span, text[span.Start:span.End] is guaranteed to be valid
// UTF-8 boundaries matching the original source substring.
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// IsValid reports whether the span is non-empty and well-formed.
func (s Span) IsValid() bool {
	return s.Start >= 0 && s.End > s.Start
}

// Interpretation describes one plausible exact numeric reading of an ambiguous
// numeric expression (for example, "1,234" as 1234 with comma grouping or 1.234
// with comma decimal separator).
type Interpretation struct {
	Amount            Amount `json:"amount"`
	DecimalSeparator  string `json:"decimal_separator,omitempty"`
	GroupingSeparator string `json:"grouping_separator,omitempty"`
	Pattern           string `json:"pattern"`
}

// Price represents a monetary expression extracted from unstructured text.
//
// When NumericAmbiguous is false, Amount holds the exact resolved monetary value.
// When NumericAmbiguous is true, Amount is unset (Amount.IsSet() == false) and
// Interpretations contains all plausible exact readings.
//
// Currency holds ONLY the raw currency token actually observed in the original
// input string (matching text[CurrencySpan.Start:CurrencySpan.End]). When
// currency metadata was supplied via Options.CurrencyHint for a currencyless
// input, Currency remains "", CurrencySpan is zero, and CurrencyFromHint is true.
//
// When CurrencyAmbiguous is true, CurrencyCode is "" and CandidateCurrencies
// lists the sorted ISO 4217 codes associated with the observed or hinted symbol.
type Price struct {
	Amount              Amount           `json:"amount"`
	AmountText          string           `json:"amount_text"`
	Currency            string           `json:"currency,omitempty"`
	CurrencyCode        string           `json:"currency_code,omitempty"`
	CurrencyAmbiguous   bool             `json:"currency_ambiguous"`
	CurrencyFromHint    bool             `json:"currency_from_hint,omitempty"`
	CandidateCurrencies []string         `json:"candidate_currencies,omitempty"`
	NumericAmbiguous    bool             `json:"numeric_ambiguous"`
	Interpretations     []Interpretation `json:"interpretations,omitempty"`
	Negative            bool             `json:"negative"`
	Raw                 string           `json:"raw"`
	Start               int              `json:"start"`
	End                 int              `json:"end"`
	AmountSpan          Span             `json:"amount_span"`
	CurrencySpan        Span             `json:"currency_span"`
}

// IsResolved reports whether the numeric amount is unambiguously resolved.
// Note that a resolved amount may still have CurrencyAmbiguous == true (e.g. "$100").
func (p Price) IsResolved() bool {
	return !p.NumericAmbiguous && p.Amount.IsSet()
}

// Diagnostic records a non-fatal observation about candidate evaluation or
// rejected/ambiguous monetary spans. Diagnostics never echo sensitive raw
// input text.
type Diagnostic struct {
	Code    string `json:"code"`
	Span    Span   `json:"span"`
	Message string `json:"message"`
}

// ExtractResult is returned by ExtractDetailed and exposes both extracted prices
// and bounded non-sensitive diagnostics.
type ExtractResult struct {
	Prices      []Price      `json:"prices"`
	Diagnostics []Diagnostic `json:"diagnostics,omitempty"`

	hasMalformedMonetary   bool
	hasConflictingCurrency bool
}
