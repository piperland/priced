# Priced Qualification Report (`v0.1.0`)

## Acceptance Gate Summary

| Dataset / Gate | Category | Target | Measured Result | Status |
|---|---|---:|---:|---|
| Externally sourced real-world corpus (`testdata/external_corpus.json`) | External real-world | >= 99% | 105/105 (100.00%) | PASS |
| Mandatory canonical unit fixtures (`priced_test.go`) | Unit / canonical | 100% | 20/20 (100.00%) | PASS |
| CTO closure regressions (`cto_regressions_test.go`) | Regression | 100% | 100% (malformed, quantities, conflicts, overflow) | PASS |
| Curated regression corpus (`testdata/independent_corpus.json`) | Curated regression | >= 99% | 120/120 (100.00%) | PASS |
| Frozen held-out corpus (`testdata/heldout_eval.json`) | Held-out regression | >= 99% | 56/56 (100.00%) | PASS |
| Parameterized valid single-price suite (`qualification_test.go`) | Template regression | >= 99% | 2,204/2,204 (100.00%) | PASS |
| Parameterized multi-price suite (`qualification_test.go`) | Template regression | >= 97% | 600/600 (100.00%) | PASS |
| Parameterized ambiguous suite (`qualification_test.go`) | Template regression | 100% safely handled | 600/600 (100.00%) | PASS |
| Parameterized negative/non-price suite (`qualification_test.go`) | Template regression | 0 false positives | 0 / 2,100 (0.00%) | PASS |
| Generated exact decimal round-trips (`property_test.go`) | Property-based | >= 10,000, 0 errors | 12,000/12,000 (100.00%) | PASS |
| Wrong monetary amounts / wrong currency / invalid spans | Zero-tolerance | 0 | 0 | PASS |
| Core statement coverage (`go test -cover`) | Quality gate | >= 90% | 92.9% | PASS |
| Race detector (`go test -race -shuffle=on ./...`) | Concurrency | 0 races | 0 races | PASS |
| Static analysis (`go vet`, `staticcheck v0.8.2 / 2026.2.2`) | Static analysis | 0 warnings | 0 warnings | PASS |
| Vulnerability scan (`govulncheck@v1.10.0`) | Security | 0 vulns | 0 vulnerabilities found | PASS |

See [testdata/PROVENANCE.md](../testdata/PROVENANCE.md) for dataset separation, external source attributions, licensing, deduplication, and SHA-256 checksums.

## Defects Exposed by External Corpus

Executing `TestExternalSourcedCorpus` exposed one severe monetary truncation defect on European Union Your Europe text (`EXT-048`: `"If you plan to enter or leave the EU with €10 000 in cash..."`): `"in"` matched the inches abbreviation in `measurementUnits`, causing `shouldNotMergeSpaceGroup` to split `€10 000` into `€10`. Fixed in `scanner.go` by excluding prose-colliding short unit abbreviations (`a`, `in`, `us`, `em`, `mi`, `ma`, `v`, `s`, `l`) from the space-grouping guard, with permanent regressions added in `cto_regressions_test.go`.

## Native Fuzz Testing

Executed with `go1.27.4 linux/amd64` (including post-closure requalification after scanner hardening):

| Target | Cumulative Executions | Crashes / Panics / Span Errors |
|---|---:|---:|
| `FuzzParse` | 500,000+ | 0 |
| `FuzzExtract` | 500,000+ | 0 |
| `FuzzParseAmount` | 250,000+ | 0 |
| **Total** | **1,250,000+** | **0** |

## Platform Qualification

- **Native execution & `-race`**: Verified on `linux/amd64` locally and on Ubuntu, macOS, and Windows in GitHub Actions (Go `1.26` and `1.27`).
- **Cross-compilation (`CGO_ENABLED=0` building `./cmd/priced`)**: Verified passing on `linux/amd64`, `linux/arm64`, `linux/386`, `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`, and `js/wasm`.
