// Command priced extracts monetary amounts and currency information from text.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/piperland/priced"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("priced", flag.ContinueOnError)
	fs.SetOutput(stderr)

	extractMode := fs.Bool("extract", false, "extract all monetary expressions instead of requiring a single price")
	jsonOut := fs.Bool("json", false, "emit structured JSON output")
	locale := fs.String("locale", "", "BCP-47 locale hint (e.g. en-US, de-DE, en-IN)")
	decSep := fs.String("decimal", "", "explicit decimal separator (e.g. . or ,)")
	grpSep := fs.String("grouping", "", "explicit grouping separator (e.g. , or .)")
	currencyHint := fs.String("currency", "", "ISO 4217 currency code or symbol hint")
	allowCurrencyless := fs.Bool("currencyless", false, "allow currencyless numeric extraction")
	allowAcctParens := fs.Bool("accounting-parens", false, "treat parenthesized amounts like ($50) as negative")
	strict := fs.Bool("strict", false, "reject formatting that does not match configured separators")
	explain := fs.Bool("explain", false, "include ambiguity interpretations and diagnostics")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	var input string
	if fs.NArg() > 0 {
		input = strings.Join(fs.Args(), " ")
	} else {
		data, err := io.ReadAll(io.LimitReader(stdin, priced.DefaultMaxInputBytes+1))
		if err != nil {
			fmt.Fprintf(stderr, "error reading stdin: %v\n", err)
			return 1
		}
		input = strings.TrimRight(string(data), "\r\n")
	}

	opts := priced.Options{
		Locale:                *locale,
		DecimalSeparator:      *decSep,
		GroupingSeparator:     *grpSep,
		CurrencyHint:          *currencyHint,
		AllowCurrencyless:     *allowCurrencyless,
		AllowAccountingParens: *allowAcctParens,
		StrictFormatting:      *strict,
	}

	if *extractMode {
		res, err := priced.ExtractDetailed(input, opts)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if *jsonOut {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			if *explain {
				_ = enc.Encode(res)
			} else {
				_ = enc.Encode(res.Prices)
			}
			return 0
		}
		for _, p := range res.Prices {
			printPriceLine(stdout, p, *explain)
		}
		return 0
	}

	p, err := priced.ParseWithOptions(input, opts)
	if err != nil {
		if *jsonOut && p.NumericAmbiguous {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(p)
		} else if *explain && p.NumericAmbiguous {
			printPriceLine(stdout, p, true)
		}
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if *jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(p)
		return 0
	}
	printPriceLine(stdout, p, *explain)
	return 0
}

func printPriceLine(w io.Writer, p priced.Price, explain bool) {
	cur := p.CurrencyCode
	if cur == "" {
		cur = p.Currency
	}
	if p.NumericAmbiguous {
		fmt.Fprintf(w, "AMBIGUOUS\t%s\t[%d:%d]\n", cur, p.Start, p.End)
		if explain {
			for _, interp := range p.Interpretations {
				fmt.Fprintf(w, "  interpretation: %s (%s)\n", interp.Amount.String(), interp.Pattern)
			}
		}
		return
	}
	if cur != "" {
		fmt.Fprintf(w, "%s\t%s\n", p.Amount.String(), cur)
	} else {
		fmt.Fprintf(w, "%s\n", p.Amount.String())
	}
	if explain && p.CurrencyAmbiguous {
		fmt.Fprintf(w, "  currency ambiguous: %s (%s)\n", p.Currency, strings.Join(p.CandidateCurrencies, ","))
	}
}
