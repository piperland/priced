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
- Returns `(partialPrice, *AmbiguousAmountError)` (wrapping `ErrAmbiguousAmount`) when the numeric format is genuinely ambiguous (for example, `$1,234` without locale/separator hints).
- Accepts standalone currencyless numeric strings (such as `"1299.99"` or `"1 299,99"`) when the entire trimmed input is a single valid numeric expression.

### `Extract`, `ExtractWithOptions`, & `ExtractDetailed`
Extracts all monetary expressions in left-to-right order without overlapping spans.
- By default (`AllowCurrencyless: false`), only currency-anchored monetary expressions are extracted.
- Numerically ambiguous expressions are preserved in the returned slice with `NumericAmbiguous == true`, unset `Amount` (`Amount.IsSet() == false`), and all plausible exact readings in `Interpretations`.
- `ExtractDetailed` additionally returns bounded non-sensitive `Diagnostics`.

## Core Types

- `Amount`: Immutable exact decimal value type (`IsSet`, `String`, `IsZero`, `IsNegative`, `Sign`, `Scale`, `IntegerPart`, `FractionalPart`, `Cmp`, `Equal`, `ExactEqual`, `BigRat`, `Int64`, `Float64`, `MarshalJSON`/`UnmarshalJSON`, `MarshalText`/`UnmarshalText`).
- `Price`: Extracted monetary expression (`Amount`, `AmountText`, `Currency`, `CurrencyCode`, `CurrencyAmbiguous`, `CandidateCurrencies`, `NumericAmbiguous`, `Interpretations`, `Negative`, `Raw`, `Start`, `End`, `AmountSpan`, `CurrencySpan`, `IsResolved()`).
- `Options`: `Locale`, `DecimalSeparator`, `GroupingSeparator`, `CurrencyHint`, `AllowCurrencyless`, `AllowAccountingParens`, `StrictFormatting`, `HeuristicMode`, `Limits`.
- `Limits`: `MaxInputBytes`, `MaxCandidates`, `MaxResults`, `MaxDigits`, `MaxScale`, `MaxCurrencyLen`, `MaxDiagnostics`.

## Sentinel & Typed Errors

All errors support `errors.Is`:
- `ErrNoPrice`
- `ErrMultiplePrices`
- `ErrAmbiguousAmount` (`*AmbiguousAmountError`)
- `ErrConflictingOptions` (`*OptionError`)
- `ErrMalformedNumber`
- `ErrInvalidUTF8`
- `ErrUnsupportedOption` (`*OptionError`)
- `ErrLimitExceeded` (`*LimitError`)
