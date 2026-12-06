# Currency Data Provenance

Priced embeds static, immutable currency tables in `currency_data.go` and never fetches currency metadata at runtime.

## Upstream Sources

1. **ISO 4217 Maintenance Agency (SIX Financial Information)**
   - Dataset: ISO 4217 List One — Active circulating alphabetic currency codes (2026 edition).
   - Coverage: 156 active ISO 4217 alphabetic codes (including `SLE`, `XCG`, `ZWG`).
   - Exclusions: Historic/withdrawn codes (List Three), test/no-currency codes (`XTS`, `XXX`), precious-metal codes (`XAU`, `XAG`, `XPT`, `XPD`), and non-ISO cryptocurrency tickers are intentionally excluded from `iso4217Active` in `v0.1.0`.

2. **Unicode CLDR v46**
   - Source: Unicode Common Locale Data Repository (`https://cldr.unicode.org/`), licensed under Unicode License v3.
   - Coverage: Standard and narrow currency symbols, region-qualified dollar/yen/pound prefixes (`US$`, `CA$`, `AU$`, `NZ$`, `HK$`, `S$`, `R$`, `CN¥`, `JP¥`, etc.), and localized abbreviations (`zł`, `Kč`, `TL`, `Rp`, `RM`, `Ft`, `lei`, `руб.`, `грн.`, `лв.`, Arabic currency abbreviations).

## Ambiguity Classification Policy

Any symbol used by two or more active ISO 4217 currencies is explicitly classified as ambiguous (`CurrencyAmbiguous: true`, `CurrencyCode: ""`) unless disambiguated by an adjacent compatible ISO code, `CurrencyHint`, or `Locale`:

- `$`, `＄`: 28 active dollar/peso ISO 4217 currencies
- `¥`, `￥`: `CNY`, `JPY`
- `£`, `￡`: `EGP`, `FKP`, `GBP`, `GIP`, `LBP`, `SDG`, `SHP`, `SSP`, `SYP`
- `kr`, `kr.`, `Kr`, `Kr.`, `KR`: `DKK`, `ISK`, `NOK`, `SEK`
- `Rs`, `Rs.`, `RS`, `RS.`, `₨`: `INR`, `LKR`, `MUR`, `NPR`, `PKR`, `SCR`
- `Fr`, `Fr.`: `CHF`, `XAF`, `XOF`, `XPF`

## Updating Currency Data

Currency definitions are isolated in `currency_data.go`. Adding or updating an ISO code or symbol requires editing only `currency_data.go` and running `go test -race ./...` without modifying the scanning engine.
