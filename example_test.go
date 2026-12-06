package priced_test

import (
	"errors"
	"fmt"

	"github.com/piperland/priced"
)

func ExampleParse() {
	result, err := priced.Parse("Only €1.299,99")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Amount.String())
	fmt.Println(result.CurrencyCode)
	// Output:
	// 1299.99
	// EUR
}

func ExampleExtract() {
	prices, err := priced.Extract("Was $99.99, now $79.99")
	if err != nil {
		panic(err)
	}
	for _, p := range prices {
		fmt.Printf("%s (raw=%q, currency=%q, ambiguous=%v)\n",
			p.Amount.String(), p.Raw, p.Currency, p.CurrencyAmbiguous)
	}
	// Output:
	// 99.99 (raw="$99.99", currency="$", ambiguous=true)
	// 79.99 (raw="$79.99", currency="$", ambiguous=true)
}

func ExampleParseWithOptions_locale() {
	p, err := priced.ParseWithOptions("$1,234", priced.Options{Locale: "en-US"})
	if err != nil {
		panic(err)
	}
	fmt.Println(p.Amount.String(), p.CurrencyCode)
	// Output:
	// 1234 USD
}

func ExampleParse_ambiguous() {
	p, err := priced.Parse("$1,234")
	if errors.Is(err, priced.ErrAmbiguousAmount) {
		fmt.Println("ambiguous:", p.NumericAmbiguous)
		for _, interp := range p.Interpretations {
			fmt.Println(interp.Pattern, interp.Amount.String())
		}
	}
	// Output:
	// ambiguous: true
	// western_grouping 1234
	// decimal 1.234
}
