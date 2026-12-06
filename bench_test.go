package priced

import (
	"strings"
	"testing"
)

func BenchmarkParsePlainNumeric(b *testing.B) {
	in := "1299.99"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseCurrencyPrefix(b *testing.B) {
	in := "Only $1,299.99"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseCurrencySuffix(b *testing.B) {
	in := "1.299,99 €"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseIndianGrouping(b *testing.B) {
	in := "₹1,25,000.50"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseUnicodeArabic(b *testing.B) {
	in := "ر.س ١٬٢٣٤٫٥٦"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseAmbiguous(b *testing.B) {
	in := "$1,234"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = Parse(in)
	}
}

func BenchmarkExtractNoPriceText(b *testing.B) {
	in := "Released on 2026-12-06, version 1.2.3, server 192.168.1.1, discount 25%, weight 1,250 g."
	b.SetBytes(int64(len(in)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Extract(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExtractMultiplePrices(b *testing.B) {
	in := "Was $99.99, now $79.99. Shipping $5.00, total $84.99 (or €78,50 in EU)."
	b.SetBytes(int64(len(in)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Extract(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExtractLongProductDescription_4KB(b *testing.B) {
	para := "High-performance stainless steel espresso machine with PID temperature control, 15 bar pump, 2.5 L reservoir, SKU 98765432, version 2.4.1. "
	in := strings.Repeat(para, 28) + "Special launch price: €1.299,99 (MSRP €1.599,00)."
	b.SetBytes(int64(len(in)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Extract(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExtractLargeInput_64KB(b *testing.B) {
	chunk := "Catalog description without prices, weight 450 g, release 2026-12-06, build 4.12.0. "
	in := strings.Repeat(chunk, 780) + "Final quote: USD 14,950.00."
	b.SetBytes(int64(len(in)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := ExtractWithOptions(in, Options{Limits: Limits{MaxCandidates: 4096}}); err != nil {
			b.Fatal(err)
		}
	}
}
