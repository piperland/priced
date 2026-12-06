# Priced Architecture

Priced is a zero-dependency, pure-Go library organized around a deterministic single-pass UTF-8 scanner and an exact decimal interpreter.

## Component Decomposition

| File | Responsibility |
|---|---|
| `amount.go` | Immutable exact decimal `Amount` value type (no internal floating-point) |
| `currency_data.go` | Static ISO 4217 active codes (156) and CLDR currency symbol tables |
| `currency.go` | Immutable byte-trie currency matcher initialized once at startup, lexical boundary checks, and hint/locale resolution |
| `digits.go` | Multi-script Unicode decimal digit decoding and separator classification |
| `number.go` | Deterministic separator/grouping validator and ambiguity generator |
| `options.go` | BCP-47 locale table, option validation, and conflict detection |
| `scanner.go` | Linear-time single-pass UTF-8 scanner, URL/phone/unit/date/percent rejection, Euro infix decimal handling, exact byte-span tracking |
| `priced.go` | Public `Parse`, `ParseWithOptions`, `Extract`, `ExtractWithOptions`, `ExtractDetailed` entrypoints and standalone numeric parsing |
| `limits.go` | Default and configurable resource bounds |
| `types.go` / `errors.go` | Public structs and typed/sentinel errors |
| `cmd/priced/main.go` | Optional thin CLI calling only the public library API |

## Key Design Properties

- **No regex engine in the hot path**: Tokenization, currency lookup (byte trie), and separator validation are deterministic state machines with bounded O(1) lookahead (`maxInlineSpaceRunes = 8`).
- **Original-source UTF-8 byte offsets**: Input is never normalized with NFKC or whitespace-collapsed before scanning; every span slices `text[Start:End]` cleanly at valid UTF-8 rune boundaries.
- **Concurrency safety**: All lookup tables are immutable after `init()`; all scan state is stack/call-local.
- **Pure Go**: Zero external runtime dependencies, `CGO_ENABLED=0`, no `unsafe`, no assembly.
