# Priced API Reference

Package import path: `github.com/piperland/priced`

## Top-Level Functions

```go
func Parse(text string) (Price, error)
func ParseWithOptions(text string, opts Options) (Price, error)
func Extract(text string) ([]Price, error)
func ExtractWithOptions(text string, opts Options) ([]Price, error)
func ExtractDetailed(text string, opts Options) (ExtractResult, error)
func ParseAmount(s string) (Amount, error)
func IsSupportedCurrencyCode(code string) bool
func SupportedCurrencyCodes() []string
func LookupCurrencySymbol(token string) ([]string, bool)
```

### `Parse` & `ParseWithOptions`
Extracts a single monetary expression from `text`.
- Returns `ErrNoPrice` if no price is present.
- Returns `ErrMultiplePrices` if more than one price is present.
- Returns `ErrConflictingCurrency` if contradictory currency markers appear adjacent to the same monetary amount (e.g. `"$100 EUR"`, `"EUR $100"`, `"€100 USD"`, `"USD 100 CAD"`).
- Returns `ErrMalformedNumber` if a currency-anchored monetary expression has a malformed numeric format (e.g. `"$1,,234"`, `"$12..50"`, `"$1.2.3"`, `"$1٢3"`), even if another valid price appears elsewhere in the string.
- Returns `ErrConflictingOptions` if caller-supplied options contradict each other or contradict explicit currency evidence in the input (e.g. `"€100"` with `CurrencyHint: "USD"`).
- Returns `(partialPrice, *AmbiguousAmountError)` (wrapping `ErrAmbiguousAmount`) when the numeric format is genuinely ambiguous (for example, `"$1,234"` without locale/separator hints).
- Accepts standalone currencyless numeric strings (such as `"1299.99"` or `"1 299,99"`) when the entire trimmed input is a single valid numeric expression.

### `Extract`, `ExtractWithOptions`, & `ExtractDetailed`
Extracts all monetary expressions in left-to-right order without overlapping spans.
- By default (`AllowCurrencyless: false`), only currency-anchored monetary expressions are extracted.
- Numerically ambiguous expressions are preserved in the returned slice with `NumericAmbiguous == true`, unset `Amount` (`Amount.IsSet() == false`), and all plausible exact readings in `Interpretations`.
- `ExtractDetailed` additionally returns bounded non-sensitive `Diagnostics` (including `"malformed_number"`, `"conflicting_currency"`, `"ambiguous_amount"`, `"ambiguous_currency"`).

## Core Types

- `Amount`: Immutable exact decimal value type (`IsSet`, `String`, `IsZero`, `IsNegative`, `Sign`, `Scale`, `IntegerPart`, `FractionalPart`, `Cmp`, `Equal`, `ExactEqual`, `BigRat`, `Int64`, `Float64`, `MarshalJSON`/`UnmarshalJSON`, `MarshalText`/`UnmarshalText`).
- `Price`: Extracted monetary expression (`Amount`, `AmountText`, `Currency`, `CurrencyCode`, `CurrencyAmbiguous`, `CurrencyFromHint`, `CandidateCurrencies`, `NumericAmbiguous`, `Interpretations`, `Negative`, `Raw`, `Start`, `End`, `AmountSpan`, `CurrencySpan`, `IsResolved()`).
  - **Observed-currency invariant**: `Price.Currency` holds ONLY a raw currency token observed in the original input string (`p.Currency != ""` iff `p.CurrencySpan.IsValid()` and `text[p.CurrencySpan.Start:p.CurrencySpan.End] == p.Currency`). When currency metadata is supplied by `Options.CurrencyHint` for a currencyless amount, `Price.Currency == ""`, `Price.CurrencySpan` is zero, and `Price.CurrencyFromHint == true`.
- `Options`: `Locale`, `DecimalSeparator`, `GroupingSeparator`, `CurrencyHint`, `AllowCurrencyless`, `AllowAccountingParens`, `StrictFormatting`, `HeuristicMode`, `Limits`.
- `Limits`: `MaxInputBytes`, `MaxCandidates`, `MaxResults`, `MaxDigits`, `MaxScale`, `MaxCurrencyLen`, `MaxDiagnostics`.

## Sentinel & Typed Errors

All errors support `errors.Is`:
- `ErrNoPrice`
- `ErrMultiplePrices`
- `ErrAmbiguousAmount` (`*AmbiguousAmountError`)
- `ErrConflictingCurrency`
- `ErrConflictingOptions` (`*OptionError`)
- `ErrMalformedNumber`
- `ErrInvalidUTF8`
- `ErrUnsupportedOption` (`*OptionError`)
- `ErrLimitExceeded` (`*LimitError`)
