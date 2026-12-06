# Priced

Extract exact monetary amounts and currency information from messy, unstructured, internationally formatted text in Go.

Priced is a focused, zero-dependency pure-Go library built for e-commerce pipelines, web scrapers, price monitors, invoice and catalog ingestion, and data extraction workloads where silent rounding or guessed separators are unacceptable.

## Features

- **Exact decimal representation (`Amount`)**: No internal `float32` or `float64` arithmetic; preserves original fractional scale (e.g. `12.50` retains scale 2) and arbitrary precision within configurable resource bounds.
- **Explicit ambiguity handling**: Never silently guesses `1,234` as `1234` or `$100` as `USD`. Numeric ambiguity exposes all plausible exact `Interpretation`s; currency symbol ambiguity preserves the raw token and lists candidate ISO 4217 codes.
- **International formatting**: Western (`1,234,567.89`), European (`1.234.567,89`), Indian (`12,34,567.89`), space/NBSP/NNBSP (`1 299,50`, `1\u00a0234,56`, `1\u202f234,56`), Swiss apostrophe (`1'234.56`, `1’234.56`), Arabic (`١٬٢٣٤٫٥٦`), Persian (`۱۲۳۴٫۵۶`), Devanagari (`१,२५,०००.५०`), Bengali (`১,২৫,০০০.৫০`), and full-width (`１２３４．５６`).
- **Multiple-price extraction**: Extracts monetary expressions in deterministic order with heuristics designed to avoid merging common quantities, percentages, dates, versions, and product IDs.
- **Exact UTF-8 byte source spans**: `text[p.Start:p.End] == p.Raw` holds across multibyte currency symbols, Unicode digits, emoji, and RTL text.
- **Bounded & concurrent-safe**: Zero global mutable state, deterministic single-pass scanner, configurable resource limits (`MaxInputBytes`, `MaxCandidates`, `MaxResults`, `MaxDigits`, `MaxScale`), and `CGO_ENABLED=0` compatibility.

## Installation

```bash
go get github.com/piperland/priced
```

After `v0.1.0` is published:

```bash
go get github.com/piperland/priced@v0.1.0
```

Requires **Go 1.26** or later. Zero external runtime dependencies.

## Quick Start

### Single-Price Parsing

```go
package main

import (
	"fmt"

	"github.com/piperland/priced"
)

func main() {
	result, err := priced.Parse("Only €1.299,99")
	if err != nil {
		panic(err)
	}

	fmt.Println(result.Amount.String()) // 1299.99
	fmt.Println(result.CurrencyCode)    // EUR
	fmt.Println(result.Raw)             // €1.299,99
}
```

### Multiple-Price Extraction

```go
prices, err := priced.Extract("Was $99.99, now $79.99")
if err != nil {
	panic(err)
}
for _, p := range prices {
	fmt.Printf("%s raw=%q span=[%d:%d] currency=%q ambiguous=%v\n",
		p.Amount.String(), p.Raw, p.Start, p.End, p.Currency, p.CurrencyAmbiguous)
}
```

### Ambiguity Handling & Explicit Configuration

Without locale or separator hints, `$1,234` is both currency-ambiguous (`$` maps to 28 ISO 4217 dollar/peso currencies) and numerically ambiguous (`1234` vs `1.234`):

```go
p, err := priced.Parse("$1,234")
// errors.Is(err, priced.ErrAmbiguousAmount) == true
// p.NumericAmbiguous == true
// p.Interpretations: [{Amount: 1234, Pattern: "western_grouping"}, {Amount: 1.234, Pattern: "decimal"}]

// Resolve explicitly with Locale or DecimalSeparator / CurrencyHint:
resolved, err := priced.ParseWithOptions("$1,234", priced.Options{
	Locale: "en-US",
})
// resolved.Amount.String() == "1234"
// resolved.CurrencyCode == "USD"
```

### International Formatting Examples

| Input | Exact Amount | Raw Currency | ISO Currency | Notes |
|---|---:|---|---|---|
| `Only $1,299.99` | `1299.99` | `$` | `""` (ambiguous) | 28 candidate dollar currencies |
| `1.299,99 €` | `1299.99` | `€` | `EUR` | European grouping + comma decimal |
| `₹1,25,000.50` | `125000.50` | `₹` | `INR` | Indian 2-2-3 grouping |
| `CHF 1'250.00` | `1250.00` | `CHF` | `CHF` | Swiss apostrophe grouping |
| `1 299,50 zł` | `1299.50` | `zł` | `PLN` | Space grouping + comma decimal |
| `ر.س ١٬٢٣٤٫٥٦` | `1234.56` | `ر.س` | `SAR` | Arabic-Indic digits + Arabic separators |
| `￥１２３４．５６` | `1234.56` | `￥` | `""` (ambiguous) | Full-width digits; `CNY`/`JPY` |
| `1,235€99` | `1235.99` | `€` | `EUR` | European infix currency decimal |

### Source Offsets

Every `Price` records zero-based half-open `[Start, End)` UTF-8 byte offsets into the original input string, plus `AmountSpan` and `CurrencySpan`. Priced never runs NFKC or collapses whitespace before computing spans.

```go
text := "🔥 Sale: €49,95 🎉"
p, _ := priced.Parse(text)
// text[p.Start:p.End] == "€49,95"
```

## Optional CLI

A thin CLI wrapper using only the public API is available under `cmd/priced`:

```bash
echo 'Only €1.299,99' | go run ./cmd/priced
# 1299.99	EUR

echo 'Was $99.99, now $79.99' | go run ./cmd/priced -extract -json
```

## Supported Currencies and Digit Systems

- **Currencies**: 156 active ISO 4217 alphabetic codes plus 80+ unambiguous and ambiguous Unicode/localized currency symbols (see [docs/CURRENCY_PROVENANCE.md](docs/CURRENCY_PROVENANCE.md)).
- **Digit systems**: ASCII (`0-9`), Full-width (`０-９`), Arabic-Indic (`٠-٩`), Extended Arabic-Indic / Persian (`۰-۹`), Devanagari (`०-९`), and Bengali (`০-৯`). Mixed digit scripts within a single numeric token are rejected.

## Known Limitations & Non-Goals

Priced extracts monetary values from text. It does **not** perform monetary arithmetic, currency conversion, exchange-rate lookup, payment validation, merchant authentication, HTML parsing, or OCR verification. Text-word currency names (such as `"dollars"` or `"euros"`), non-ISO cryptocurrency tickers, and semantic price roles (`"was"` vs `"now"`) are intentionally out of scope for `v0.1.0`.

**Space grouping and adjacent quantities**: Priced supports international space-grouped amounts (such as `1 299,50 zł` and `€10 000`) and applies lexical heuristics to avoid absorbing common trailing quantities, percentages, and measurement units (such as `$10 123 items` or `35 € 99%`). Because these guards rely on curated lexicons and local syntactic context rather than semantic natural-language understanding, they cannot guarantee universal protection against ambiguous surrounding text—for example, an unrecognized or domain-specific non-English quantity noun after a 3-digit integer (e.g., `$10 123 widgets`) or unseparated tabular columns can still be interpreted as a space-grouped integer. Callers processing structured tables or fixed-locale feeds should split fields before parsing or configure explicit `GroupingSeparator` / `StrictFormatting` options.

## Security Considerations

- Priced processes untrusted text using bounded resource limits (`DefaultMaxInputBytes = 1 MiB`, `DefaultMaxCandidates = 1024`, `DefaultMaxResults = 256`, `DefaultMaxDigits = 64`, `DefaultMaxScale = 32`).
- Diagnostics never echo raw input text.
- Priced makes zero network calls and performs zero automatic logging.
- Extracted values reflect only what appears in the source text and must be independently validated by applications handling billing, payments, or accounting. See [SECURITY.md](SECURITY.md).

## Benchmarks

Measured on `linux/amd64`, Intel Xeon Platinum 8481C, Go `1.27.4` (`go test -run=^$ -bench=. -benchmem -count=3`):

| Benchmark | Time / op | Throughput | Bytes / op | Allocs / op |
|---|---:|---:|---:|---:|
| `ParsePlainNumeric` | 419 ns | — | 24 B | 3 |
| `ParseCurrencySuffix` (`1.299,99 €`) | 754 ns | — | 392 B | 9 |
| `ParseIndianGrouping` (`₹1,25,000.50`) | 853 ns | — | 504 B | 11 |
| `ParseUnicodeArabic` (`ر.س ١٬٢٣٤٫٥٦`) | 866 ns | — | 392 B | 9 |
| `ParseCurrencyPrefix` (`Only $1,299.99`) | 1,084 ns | — | 872 B | 10 |
| `ExtractNoPriceText` | 3,445 ns | 25.5 MB/s | 336 B | 3 |
| `ExtractLongProductDescription_4KB` | 174.9 µs | 22.6 MB/s | 1,010 B | 18 |
| `ExtractLargeInput_64KB` | 2.64 ms | 24.8 MB/s | 8,512 B | 16 |

See [docs/BENCHMARKS.md](docs/BENCHMARKS.md) for full methodology and Python `price-parser` 0.5.1 comparisons.

## Documentation

- [docs/API.md](docs/API.md) — Public API reference and error contract
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — Scanner and interpreter design
- [docs/SPEC.md](docs/SPEC.md) — Exact decimal, separator, ambiguity, and span specification
- [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md) — Comparison with Python `price-parser` 0.5.1
- [docs/BENCHMARKS.md](docs/BENCHMARKS.md) — Reproducible benchmark methodology and results
- [docs/QUALIFICATION.md](docs/QUALIFICATION.md) — Corpora, fuzzing, coverage, and acceptance gates
- [docs/CURRENCY_PROVENANCE.md](docs/CURRENCY_PROVENANCE.md) — ISO 4217 and CLDR data provenance

## License

MIT License — see [LICENSE](LICENSE).
