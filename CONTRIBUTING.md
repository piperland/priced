# Contributing to Priced

Thank you for your interest in contributing to Priced.

## Engineering Principles

Priced prioritizes financial correctness and explicit uncertainty over convenience:

- Never introduce binary floating-point arithmetic into monetary parsing or storage.
- Never silently guess ambiguous decimal separators or resolve ambiguous currency symbols (`$`, `¥`, `£`, `kr`, `Rs.`) to a single ISO code without explicit context.
- Preserve exact zero-based UTF-8 byte offsets into the original input string.
- Keep zero external runtime dependencies unless strictly justified.
- Maintain linear-time scanning and enforce `Limits` across all entrypoints.

## Running Checks Locally

```bash
go fmt ./...
go vet ./...
staticcheck ./...
go test -race -shuffle=on -cover ./...
go test -run=^$ -fuzz=^FuzzParse$ -fuzztime=10s .
go mod verify
```

## Regression Fixtures

Every bug fix must include a permanent regression test documenting the exact failure mode it prevents.
