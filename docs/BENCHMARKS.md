# Priced Benchmarks

## Environment

- OS / Arch: `linux/amd64` (Linux 6.12.105+)
- CPU: Intel(R) Xeon(R) Platinum 8481C (2 logical CPUs)
- Go toolchain: `go1.27.4`
- Python reference: Python 3.11.2, `scrapinghub/price-parser` v0.5.1 (commit `80bd24fd0daf79ea0917b0ee78eec8a8b4ce9d6d`)

## Reproduction Command

```bash
go test -run=^$ -bench=. -benchmem -count=3 -benchtime=500ms .
```

## Priced Results (Median of 3 Runs)

| Benchmark | ns/op | Throughput | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `BenchmarkParsePlainNumeric` | 419.0 | — | 24 | 3 |
| `BenchmarkParseCurrencySuffix` (`1.299,99 €`) | 754.4 | — | 392 | 9 |
| `BenchmarkParseIndianGrouping` (`₹1,25,000.50`) | 852.9 | — | 504 | 11 |
| `BenchmarkParseUnicodeArabic` (`ر.س ١٬٢٣٤٫٥٦`) | 865.9 | — | 392 | 9 |
| `BenchmarkParseAmbiguous` (`$1,234`) | 888.9 | — | 1,064 | 11 |
| `BenchmarkParseCurrencyPrefix` (`Only $1,299.99`) | 1,084 | — | 872 | 10 |
| `BenchmarkExtractNoPriceText` (~90 B) | 3,445 | 25.55 MB/s | 336 | 3 |
| `BenchmarkExtractMultiplePrices` (~73 B, 5 prices) | 5,455 | 13.38 MB/s | 5,624 | 27 |
| `BenchmarkExtractLongProductDescription_4KB` | 174,857 | 22.56 MB/s | 1,010 | 18 |
| `BenchmarkExtractLargeInput_64KB` | 2,641,583 | 24.81 MB/s | 8,512 | 16 |

### Linear Scaling Verification

Throughput on non-price prose remains flat at **22.6–25.6 MB/s** from 90 bytes to 64 KB with bounded allocations (16–18 allocs/op), confirming O(N) linear scanning behavior.

## Comparison Against Python `price-parser` 0.5.1

Both tools executed on identical strings (20,000 iterations in Python; Go benchmark suite for Priced). Note that Priced additionally computes exact UTF-8 byte spans, ISO 4217 currency resolution, and ambiguity checks on every call.

| Workload | Priced (Go) | Python `price-parser` 0.5.1 | Speedup |
|---|---:|---:|---:|
| `1299.99` | 419 ns/op | 2,792 ns/op | 6.7x |
| `Only $1,299.99` | 1,084 ns/op | 4,966 ns/op | 4.6x |
| `1.299,99 €` | 754 ns/op | 7,140 ns/op | 9.5x |
| `₹1,25,000.50` | 853 ns/op | 3,831 ns/op | 4.5x |
| No-price text (90 B) | 3,445 ns/op | 16,718 ns/op | 4.9x |
