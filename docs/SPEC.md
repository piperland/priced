# Priced Specification

## 1. Exact Decimal Semantics (`Amount`)

- Internal canonical form: optional `-`, integer digits without leading zeros (except `"0"`), optional `.` followed by fractional digits.
- Fractional trailing zeros are preserved (`12.50` has `Scale() == 2`).
- Leading decimal forms normalize integer part to `0` (`.75` -> `0.75`).
- Negative zero (`-0`, `-0.00`) normalizes to non-negative zero (`0`, `0.00`, `IsNegative() == false`).
- Numeric equality (`Equal`, `Cmp`) compares mathematical value (`12.50` equals `12.5`). Strict equality (`ExactEqual`) also requires identical scale.
- JSON marshaling encodes set amounts as JSON strings (`"1299.99"`) and unset amounts as `null`.

## 2. Supported Unicode Digit Systems

Single script per numeric token (mixed-script tokens are rejected):
- ASCII (`0`–`9`, U+0030–U+0039)
- Full-width (`０`–`９`, U+FF10–U+FF19)
- Arabic-Indic (`٠`–`٩`, U+0660–U+0669)
- Extended Arabic-Indic / Persian (`۰`–`۹`, U+06F0–U+06F9)
- Devanagari (`०`–`९`, U+0966–U+096F)
- Bengali (`০`–`৯`, U+09E6–U+09EF)

## 3. Separator and Grouping Rules

- Dedicated unambiguous separators: `٫` (Arabic decimal), `٬` (Arabic thousands), spaces (` `, `\u00a0`, `\u202f`, `\u2009`, `\u2007`), apostrophes (`'`, `’`, `ʼ`).
- Mixed `.` and `,`: the last separator must appear once and is decimal; all earlier separators must be the other kind and satisfy Western (`1,234,567`) or Indian (`12,34,567` for `,`) grouping.
- Single separator type appearing 2+ times: must satisfy Western or Indian grouping -> unambiguous integer; invalid grouping (e.g. `1.2.3`, `1,234,56`) is rejected.
- Single `.` or `,` appearing once without explicit locale/separator hints:
  - Right side length != 3 (e.g. `12.50`, `12,99`, `1.5`, `0.1234`): unambiguous decimal.
  - Right side length == 3 and left side is `"0"`, starts with `'0'`, or has >3 digits (e.g. `0.123`, `1234.567`): unambiguous decimal.
  - Right side length == 3 and `1 <= len(left) <= 3` with non-zero leading digit (e.g. `1,234`, `1.234`): **numerically ambiguous** unless `Locale`, `DecimalSeparator`, `GroupingSeparator`, or `HeuristicGroupThree` is configured.

## 4. Option Precedence and Conflict Detection

- `DecimalSeparator == GroupingSeparator` -> `ErrConflictingOptions`.
- `Locale` + explicit `DecimalSeparator` matching the locale's grouping separator (without overriding `GroupingSeparator`) -> `ErrConflictingOptions`.
- `Locale` + explicit `GroupingSeparator` matching the locale's decimal separator (without overriding `DecimalSeparator`) -> `ErrConflictingOptions`.
- Unrecognized `Locale`, `CurrencyHint`, `DecimalSeparator`, `GroupingSeparator`, or `HeuristicMode` -> `ErrUnsupportedOption`.

## 5. Currency Ambiguity Policy

- Exact uppercase 3-letter ISO 4217 codes (with non-letter boundaries) and unambiguous symbols (`€`, `₹`, `R$`, `US$`, `CA$`, `zł`, `CHF`, etc.) resolve `CurrencyCode`.
- Ambiguous symbols (`$`, `¥`, `£`, `kr`, `Rs.`, `Fr.`) set `CurrencyAmbiguous = true`, `CurrencyCode = ""`, and populate sorted `CandidateCurrencies`, unless disambiguated by an adjacent compatible ISO code (`$100 CAD`, `USD $100`), `CurrencyHint`, or `Locale`.

## 6. Source-Span Contract

All spans (`[Start, End)`, `AmountSpan`, `CurrencySpan`) are zero-based half-open UTF-8 byte offsets into the original input string: `0 <= Start <= End <= len(text)`, never splitting a UTF-8 code point, with `text[Start:End] == Raw`.

## 7. Space-Grouping and Quantity-Separation Limitations

When scanning unstructured text without an explicit `GroupingSeparator`, Priced treats an ASCII space followed by exactly three same-script digits as a thousands grouping separator (supporting formats such as `€10 000`, `10 000 EUR`, and `1 299,50 zł`) unless a trailing guard triggers:

- Trailing `%` / `％`, another currency token when already currency-prefixed, or a word in the curated quantity/measurement lexicons (excluding short unit abbreviations that collide with common prose words such as `in`, `a`, and `us`) prevents merging the 3-digit group.
- Euro infix notation (`35 € 99`) applies the same trailing `%` and quantity/unit guards before absorbing two trailing digits as cents.

These guards are **best-effort lexical heuristics**, not a universal semantic boundary detector:

- Domain-specific, rare, or non-English quantity nouns outside the built-in lexicons (e.g., `$10 123 widgets`), unseparated tabular columns, or bare adjacent 3-digit numbers with no trailing cue can still be merged as space-grouped thousands.
- Conversely, if a space-grouped price is immediately followed by a word that happens to be in the quantity/unit lexicon, the scanner may stop before the trailing 3-digit group unless a decimal fraction follows (e.g., `1 234,56`).
- Callers ingesting structured columns or fixed-format catalogs should isolate price fields prior to parsing or enforce `GroupingSeparator` and `StrictFormatting`.
