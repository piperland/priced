# Test Corpus Provenance and Evaluation Methodology

Priced separates test datasets by origin and role so generated parameter combinations are never misrepresented as independent real-world evidence.

## Dataset Inventory

| Dataset | Location | Distinct Count | Role | License |
|---|---|---:|---|---|
| Generated exact decimal round-trips | `property_test.go` (`TestPropertyGeneratedExactRoundTrip`) | 12,000 generated cases across 16 formatting styles | Systematic property testing | MIT (project-owned) |
| Parameterized valid/negative/ambiguous/multi regression suites | `qualification_test.go` (`TestQualificationCorpora`) | 2,204 valid, 2,100 negative, 600 ambiguous, 600 multi (derived from 38 currency specs, 12 context templates, 58 amount patterns) | Broad regression coverage | MIT (project-owned) |
| Upstream reference compatibility suite | `.agent/ref/` (pinned `scrapinghub/price-parser` v0.5.1, commit `80bd24fd0daf79ea0917b0ee78eec8a8b4ce9d6d`) | 349 unique `Example` cases | Compatibility comparison (not unseen held-out) | BSD-3-Clause (upstream, not redistributed in repo) |
| Independent curated real-world corpus | `testdata/independent_corpus.json` | 120 deduplicated hand-authored expressions | Independent real-world qualification across e-commerce, dining, travel, real estate, invoices, OCR, malformed inputs, quantity adjacency, and currency conflicts | MIT (original project-authored fixtures) |
| Frozen held-out evaluation corpus | `testdata/heldout_eval.json` | 56 deduplicated hand-authored expressions | Final held-out verification across single (30), multi (8), ambiguous (8), and negative (10) cases | MIT (original project-authored fixtures) |

## Checksums (SHA-256)

- `testdata/independent_corpus.json`: `8580fece7eae5c26ef165f37e7f96a534033887f7a50bdf10d9faad5828f8d7c`
- `testdata/heldout_eval.json`: `c3195548774ca620c4f09f28d04c5318058abd4f41bb4a13e2d0a4f82eeb07f1`

## Deduplication and Annotation Methodology

- Every JSON fixture file is deduplicated on `(input, locale, currency_hint, accounting_parens)`.
- Expected amounts, currency codes, ambiguity flags, and exact `want_interpretations` values for ambiguous inputs are authored independently of implementation output.
- Any wrong monetary amount, wrong currency assignment, missing/wrong ambiguous interpretation value, invalid UTF-8 byte span, or negative false positive fails `go test`.
