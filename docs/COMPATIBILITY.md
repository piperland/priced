# Reference Compatibility: Python `price-parser`

Priced was qualified against **Python `scrapinghub/price-parser` v0.5.1** (PyPI release 2026-03-19, GitHub commit `80bd24fd0daf79ea0917b0ee78eec8a8b4ce9d6d`, BSD-3-Clause).

## Summary of 349 Extracted Upstream Test Cases

Executed against `priced.Parse` (default conservative options):

| Classification | Count | Explanation |
|---|---:|---|
| Equivalent exact amount | 207 | Identical exact decimal value recovered |
| Multi-price detected (`ErrMultiplePrices`) | 22 | Input contains 2+ prices; Python silently returns first, Priced requires `Extract` |
| Intentional conservative numeric ambiguity | 5 | Inputs like `$1,234` or `140.600` without locale/separator hints; Python guesses thousands, Priced returns `ErrAmbiguousAmount` |
| Intentional conservative rejection / unsupported | 113 | Prose without currency (`"There are 163 products."`, `"MX924 IX"`), `"Free!"` -> `0`, malformed syntax (`"$..75"`, `"$.75,333"`), percentages (`"(-38,23%)"`), word-based currencies (`"рублей"`), single-letter `"R"` |
| Priced correct where reference is wrong | 2 | `"12x de R$ 44,00 sem juros"` (Priced: `44.00 BRL`, Python: `12`), `"3 Ausgaben für nur 14,85 EUR"` (Priced: `14.85 EUR`, Python: `3`) |
| Genuine Priced defects | **0** | Regression `"5 833,00 € -5% 6 140,00 €"` discovered during qualification was fixed and added to `TestRegressionSuite` |

## Key Behavioral Differences

1. **Numeric ambiguity (`1,234`, `1.234`)**: Python always treats 3 digits after `.` or `,` as a thousands separator. Priced reports `ErrAmbiguousAmount` by default; callers wanting Python's heuristic can opt in via `Options{HeuristicMode: priced.HeuristicGroupThree}`.
2. **ISO 4217 currency resolution & ambiguity**: Python returns only raw currency strings (`"$"`). Priced distinguishes raw `Currency` from resolved `CurrencyCode` and flags ambiguous symbols (`CurrencyAmbiguous: true`).
3. **Multiple prices**: Python silently picks the first number in text (even an installment count or quantity). Priced returns `ErrMultiplePrices` from `Parse` and extracts all prices in order via `Extract`.
4. **Negative signs**: Python drops leading `-` signs; Priced preserves negative signs (`-$12.50`, `$-12.50`, `−€12,50`) and supports opt-in accounting parentheses (`AllowAccountingParens`).
5. **Source offsets**: Python collapses whitespace before matching and does not return spans. Priced preserves exact zero-based UTF-8 byte spans into the original input.
6. **Non-price rejection**: Python parses `"Free"` as `0`, `"There are 163 products."` as `163`, and `"1 2 3 ... 30"` as a 51-digit integer. Priced rejects non-price prose by default.
