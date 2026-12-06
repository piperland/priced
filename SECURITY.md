# Security Policy

## Scope and Threat Model

Priced is a pure-Go library that parses potentially untrusted text to extract monetary expressions.

### Built-in Protections

- **Bounded resource usage**: All public entrypoints enforce `Limits` (`MaxInputBytes`, `MaxCandidates`, `MaxResults`, `MaxDigits`, `MaxScale`, `MaxCurrencyLen`, `MaxDiagnostics`) before expensive work or unbounded allocation.
- **No panics on untrusted input**: Invalid UTF-8, null bytes, mixed scripts, and pathological separator sequences return structured errors rather than panicking.
- **No external runtime dependencies, CGo, or network calls**: Zero telemetry, zero external processes, zero runtime metadata fetching.
- **Non-sensitive diagnostics**: `ExtractDetailed` diagnostics record only codes, byte spans, and generic messages; they never echo raw financial input strings.

### Financial Limitations

Priced extracts monetary values as written in text. It does **not**:

- Validate financial transactions or authenticate currencies.
- Verify marketplace prices, merchant identities, or OCR accuracy.
- Perform financial reconciliation, tax calculation, or currency conversion.

Applications handling payments, billing, accounting, or trading decisions must independently validate all extracted values against authoritative sources.

## Reporting a Vulnerability

Please report security vulnerabilities privately through GitHub Security Advisories on `piperland/priced` rather than opening a public issue. Include a minimal reproduction input and the affected Go version.
