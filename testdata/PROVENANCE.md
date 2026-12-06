# Test Corpus Provenance and Evaluation Methodology

Priced separates test datasets by origin and role so generated parameter combinations or project-authored fixtures are never misrepresented as independently sourced external observations.

## Dataset Inventory

| Dataset | Location | Distinct Count | Role | License |
|---|---|---:|---|---|
| Externally sourced real-world corpus | `testdata/external_corpus.json` | 105 deduplicated verbatim external observations | Independent external qualification across UK/US/EU public-sector prose and international currency expressions | Permissive (OGL v3.0, US Public Domain, CC BY 4.0, MIT) |
| Curated regression corpus | `testdata/independent_corpus.json` | 120 deduplicated project-authored expressions | Curated regression coverage across e-commerce, dining, travel, real estate, invoices, OCR, malformed inputs, quantity adjacency, and currency conflicts | MIT (project-owned) |
| Frozen held-out evaluation corpus | `testdata/heldout_eval.json` | 56 deduplicated project-authored expressions | Held-out regression verification across single (30), multi (8), ambiguous (8), and negative (10) cases | MIT (project-owned) |
| Upstream reference compatibility suite | `.agent/ref/` (pinned `scrapinghub/price-parser` v0.5.1, commit `80bd24fd0daf79ea0917b0ee78eec8a8b4ce9d6d`) | 349 unique `Example` cases | Compatibility comparison (not unseen held-out) | BSD-3-Clause (upstream, not redistributed in repo) |
| Parameterized valid/negative/ambiguous/multi regression suites | `qualification_test.go` (`TestQualificationCorpora`) | 2,204 valid, 2,100 negative, 600 ambiguous, 600 multi (derived from 38 currency specs, 12 context templates, 58 amount patterns) | Broad template regression coverage | MIT (project-owned) |
| Generated exact decimal round-trips | `property_test.go` (`TestPropertyGeneratedExactRoundTrip`) | 12,000 generated cases across 16 formatting styles | Systematic property testing | MIT (project-owned) |

## External Corpus Sources & Attribution (`testdata/external_corpus.json`)

All 105 entries in `testdata/external_corpus.json` were retrieved on `2026-12-06` from four independent, permissively licensed external publishers, with per-entry `source`, `source_url`, and `license` fields:

1. **UK Government — GOV.UK Content API** (32 entries: `EXT-001`–`EXT-032`)
   - Sources: `/bringing-goods-into-uk-personal-use`, `/driving-licence-fees`, `/goods-sent-from-abroad/tax-and-duty`, `/foreign-travel-advice/japan/money`, `/passport-fees`, `/standard-visitor/apply-standard-visitor-visa`, `/pay-dartford-crossing-charge`, `/get-a-passport-urgently`, `/vehicle-tax-rate-tables`.
   - License: Open Government Licence v3.0 (`https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/`). Contains public sector information licensed under the Open Government Licence v3.0.

2. **US Federal Government — Department of State & Bureau of Labor Statistics** (15 entries: `EXT-033`–`EXT-047`)
   - Sources: `https://travel.state.gov/content/travel/en/passports/how-apply/fees.html` (6 entries) and `https://www.bls.gov/news.release/cpi.nr0.htm` (9 real-world negative non-price entries).
   - License: Public Domain (17 U.S.C. § 105).

3. **European Union — Your Europe (`europa.eu`)** (7 entries: `EXT-048`–`EXT-054`)
   - Sources: `https://europa.eu/youreurope/citizens/travel/carry/carrying-cash/index_{en,de}.htm` and `https://europa.eu/youreurope/citizens/travel/passenger-rights/air/index_{en,de}.htm`.
   - License: Creative Commons Attribution 4.0 International (CC BY 4.0), © European Union (`https://european-union.europa.eu/legal-notice_en`).

4. **`RubyMoney/monetize`** (51 entries: `EXT-055`–`EXT-105`)
   - Source: `spec/monetize_spec.rb` pinned at commit `4a655271d873901f98f216b70e1da1e827a20c7c` (`https://github.com/RubyMoney/monetize/blob/4a655271d873901f98f216b70e1da1e827a20c7c/spec/monetize_spec.rb`).
   - License: MIT License (`https://github.com/RubyMoney/monetize/blob/4a655271d873901f98f216b70e1da1e827a20c7c/LICENSE`). The original copyright and permission notice is preserved verbatim below:

```text
MIT License

Copyright (c) 2025 Shane Emmons

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Checksums (SHA-256)

- `testdata/external_corpus.json`: `337ab08339335411c42f051fe8c05381dfc725664fb5e74a52382fd84c2efec2`
- `testdata/independent_corpus.json`: `8580fece7eae5c26ef165f37e7f96a534033887f7a50bdf10d9faad5828f8d7c`
- `testdata/heldout_eval.json`: `c3195548774ca620c4f09f28d04c5318058abd4f41bb4a13e2d0a4f82eeb07f1`

## Deduplication and Annotation Methodology

- Every JSON fixture file is deduplicated on `(input, locale, currency_hint, accounting_parens)` both within each file and across `external_corpus.json`, `independent_corpus.json`, and `heldout_eval.json`.
- Expected amounts, currency codes, ambiguity flags, and exact `want_interpretations` values for ambiguous inputs are annotated independently from the source text and Priced's specification before executing the test runner.
- Any wrong monetary amount, wrong currency assignment, missing/wrong ambiguous interpretation value, invalid UTF-8 byte span, or negative false positive fails `go test`.
