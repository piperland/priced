# Changelog

All notable changes to Priced will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial `v0.1.0` pre-release implementation of `github.com/piperland/priced`.
- Exact decimal `Amount` value type with preserved scale, zero internal floating-point, exact comparison (`Cmp`, `Equal`, `ExactEqual`), `BigRat()`, `Int64()`, `Float64()`, and JSON/Text marshaling.
- Single-price (`Parse`, `ParseWithOptions`) and multi-price (`Extract`, `ExtractWithOptions`, `ExtractDetailed`) APIs.
- Deterministic linear-time UTF-8 scanner with exact zero-based byte offsets (`Start`, `End`, `AmountSpan`, `CurrencySpan`).
- Explicit numeric and currency ambiguity reporting (`ErrAmbiguousAmount`, `Interpretations`, `CurrencyAmbiguous`, `CandidateCurrencies`).
- Support for 156 active ISO 4217 codes and 80+ unambiguous/ambiguous currency symbols.
- International numeric formatting (Western, European, Indian, space/NBSP/NNBSP, Swiss apostrophe, Arabic, Persian, Devanagari, Bengali, full-width, Euro infix).
- Signed amounts (`-`, `−`, `+`) and opt-in accounting parentheses (`AllowAccountingParens`).
- Configurable resource limits (`Limits`) enforced consistently across all public entrypoints.
- Optional thin CLI under `cmd/priced`.
- Comprehensive unit, property (12,000+ generated exact round-trips), qualification (5,500+ corpus cases + frozen held-out set), native fuzz (1.25M+ executions), and benchmark suites.
