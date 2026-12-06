# Priced Qualification Report (`v0.1.0`)

## Acceptance Gate Summary

| Metric | Target | Measured Result | Status |
|---|---:|---:|---|
| Mandatory canonical fixtures | 100% | 20/20 (100.00%) | PASS |
| Distinct valid single-price recovery (`qualification_test.go`) | >= 99% | 2,204/2,204 (100.00%) | PASS |
| Unambiguous multi-price extraction (`qualification_test.go`) | >= 97% | 600/600 (100.00%) | PASS |
| Unambiguous currency recognition | >= 99% | 100.00% | PASS |
| Intentionally ambiguous cases (`qualification_test.go`) | 100% safely handled | 600/600 (100.00%) | PASS |
| Frozen held-out evaluation (`testdata/heldout_eval.json`) | >= 99% | 56/56 (100.00%) | PASS |
| Generated exact decimal round-trips (`property_test.go`) | >= 10,000 cases, 0 errors | 12,000/12,000 (100.00%) | PASS |
| Negative / non-price false positives (`qualification_test.go`) | 0 | 0 / 2,100 (0.00%) | PASS |
| Wrong monetary amounts | 0 | 0 | PASS |
| Incorrect currency assignments | 0 | 0 | PASS |
| Invalid UTF-8 source spans | 0 | 0 | PASS |
| Core statement coverage (`go test -cover`) | >= 90% | 91.5% | PASS |
| Race detector (`go test -race -shuffle=on ./...`) | 0 races | 0 races | PASS |
| Static analysis (`go vet`, `staticcheck 2026.2.2`) | 0 warnings | 0 warnings | PASS |
| Vulnerability scan (`govulncheck@v1.10.0`) | 0 vulns | 0 vulnerabilities found | PASS |

## Native Fuzz Testing

Executed with `go1.27.4 linux/amd64`:

| Target | Executions | New Interesting | Crashes / Panics / Span Errors |
|---|---:|---:|---:|
| `FuzzParse` | 500,000 | 44 (total 158) | 0 |
| `FuzzExtract` | 500,000 | 60 (total 180) | 0 |
| `FuzzParseAmount` | 250,000 | 0 (total 29) | 0 |
| **Cumulative** | **1,250,000** | **104** | **0** |

During initial fuzzing, an unbounded whitespace-skipping loop was identified and hardened to O(1) (`maxInlineSpaceRunes = 8`), after which all 1,250,000 cumulative executions completed cleanly.

## Platform Qualification

- **Native execution & `-race`**: Verified on `linux/amd64` locally; Linux, Windows, and macOS native execution configured in `.github/workflows/ci.yml` on Go `1.26` and `1.27`.
- **Cross-compilation (`CGO_ENABLED=0` building `./cmd/priced`)**: Verified passing on `linux/amd64`, `linux/arm64`, `linux/386`, `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`, and `js/wasm`.
