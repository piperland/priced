package priced

import (
	"strings"
	"unicode/utf8"
)

// Options configures price parsing and extraction behavior.
// The zero value of Options uses conservative defaults: exact decimal
// preservation, explicit ambiguity reporting, currency-anchored extraction,
// and standard resource limits.
type Options struct {
	// Locale supplies a BCP-47 locale tag (for example, "en-US", "de-DE",
	// "fr-FR", "en-IN", "de-CH", "ja-JP") to resolve decimal/grouping
	// separator conventions and disambiguate matching currency symbols.
	Locale string

	// DecimalSeparator explicitly sets the decimal separator (".", ",", "٫", "．").
	DecimalSeparator string

	// GroupingSeparator explicitly sets the grouping separator
	// (",", ".", " ", "\u00a0", "\u202f", "'", "’", "٬").
	GroupingSeparator string

	// CurrencyHint supplies an expected ISO 4217 code (e.g. "USD", "CAD") or
	// recognized currency symbol to disambiguate ambiguous symbols or provide
	// currency context for currencyless amounts.
	CurrencyHint string

	// AllowCurrencyless permits extracting standalone numeric amounts without
	// currency symbols or codes in Extract / ExtractWithOptions.
	// Parse always supports standalone pure-numeric strings (e.g. "1299.99")
	// even when AllowCurrencyless is false.
	AllowCurrencyless bool

	// AllowAccountingParens interprets parenthesized monetary expressions such as
	// "($50.00)" or "(USD 100.00)" as negative amounts. Disabled by default so
	// parenthetical prose like "Shipping included ($5)" remains positive.
	AllowAccountingParens bool

	// StrictFormatting rejects separator formats that do not match the configured
	// locale or grouping separator.
	StrictFormatting bool

	// HeuristicMode selects an optional explicit disambiguation heuristic.
	// Default HeuristicNone reports ambiguity explicitly.
	HeuristicMode HeuristicMode

	// Limits overrides default resource limits. Zero-valued fields use defaults.
	Limits Limits
}

type localeFormat struct {
	decSep   sepKind
	grpSep   sepKind
	currency string
}

// localeTable maps normalized BCP-47 locale tags (lowercase) to their
// standard decimal/grouping conventions and default currency.
var localeTable = map[string]localeFormat{
	// Dot decimal, comma grouping
	"en":    {sepDot, sepComma, ""},
	"en-us": {sepDot, sepComma, "USD"},
	"en-gb": {sepDot, sepComma, "GBP"},
	"en-ca": {sepDot, sepComma, "CAD"},
	"en-au": {sepDot, sepComma, "AUD"},
	"en-nz": {sepDot, sepComma, "NZD"},
	"en-sg": {sepDot, sepComma, "SGD"},
	"en-hk": {sepDot, sepComma, "HKD"},
	"en-in": {sepDot, sepComma, "INR"},
	"en-ie": {sepDot, sepComma, "EUR"},
	"en-ph": {sepDot, sepComma, "PHP"},
	"en-my": {sepDot, sepComma, "MYR"},
	"en-ng": {sepDot, sepComma, "NGN"},
	"en-za": {sepDot, sepComma, "ZAR"},
	"ja":    {sepDot, sepComma, "JPY"},
	"ja-jp": {sepDot, sepComma, "JPY"},
	"zh":    {sepDot, sepComma, "CNY"},
	"zh-cn": {sepDot, sepComma, "CNY"},
	"zh-tw": {sepDot, sepComma, "TWD"},
	"zh-hk": {sepDot, sepComma, "HKD"},
	"ko":    {sepDot, sepComma, "KRW"},
	"ko-kr": {sepDot, sepComma, "KRW"},
	"hi":    {sepDot, sepComma, "INR"},
	"hi-in": {sepDot, sepComma, "INR"},
	"bn":    {sepDot, sepComma, "BDT"},
	"bn-bd": {sepDot, sepComma, "BDT"},
	"bn-in": {sepDot, sepComma, "INR"},
	"th":    {sepDot, sepComma, "THB"},
	"th-th": {sepDot, sepComma, "THB"},
	"he":    {sepDot, sepComma, "ILS"},
	"he-il": {sepDot, sepComma, "ILS"},
	"es-mx": {sepDot, sepComma, "MXN"},
	"ms-my": {sepDot, sepComma, "MYR"},

	// Comma decimal, dot grouping
	"de":    {sepComma, sepDot, "EUR"},
	"de-de": {sepComma, sepDot, "EUR"},
	"de-at": {sepComma, sepDot, "EUR"},
	"es":    {sepComma, sepDot, "EUR"},
	"es-es": {sepComma, sepDot, "EUR"},
	"es-ar": {sepComma, sepDot, "ARS"},
	"es-cl": {sepComma, sepDot, "CLP"},
	"es-co": {sepComma, sepDot, "COP"},
	"it":    {sepComma, sepDot, "EUR"},
	"it-it": {sepComma, sepDot, "EUR"},
	"nl":    {sepComma, sepDot, "EUR"},
	"nl-nl": {sepComma, sepDot, "EUR"},
	"nl-be": {sepComma, sepDot, "EUR"},
	"pt":    {sepComma, sepDot, "EUR"},
	"pt-pt": {sepComma, sepDot, "EUR"},
	"pt-br": {sepComma, sepDot, "BRL"},
	"tr":    {sepComma, sepDot, "TRY"},
	"tr-tr": {sepComma, sepDot, "TRY"},
	"da":    {sepComma, sepDot, "DKK"},
	"da-dk": {sepComma, sepDot, "DKK"},
	"el":    {sepComma, sepDot, "EUR"},
	"el-gr": {sepComma, sepDot, "EUR"},
	"id":    {sepComma, sepDot, "IDR"},
	"id-id": {sepComma, sepDot, "IDR"},
	"vi":    {sepComma, sepDot, "VND"},
	"vi-vn": {sepComma, sepDot, "VND"},
	"ro":    {sepComma, sepDot, "RON"},
	"ro-ro": {sepComma, sepDot, "RON"},
	"is":    {sepComma, sepDot, "ISK"},
	"is-is": {sepComma, sepDot, "ISK"},

	// Comma decimal, space grouping
	"fr":    {sepComma, sepSpace, "EUR"},
	"fr-fr": {sepComma, sepSpace, "EUR"},
	"fr-ca": {sepComma, sepSpace, "CAD"},
	"fr-be": {sepComma, sepSpace, "EUR"},
	"pl":    {sepComma, sepSpace, "PLN"},
	"pl-pl": {sepComma, sepSpace, "PLN"},
	"ru":    {sepComma, sepSpace, "RUB"},
	"ru-ru": {sepComma, sepSpace, "RUB"},
	"uk":    {sepComma, sepSpace, "UAH"},
	"uk-ua": {sepComma, sepSpace, "UAH"},
	"sv":    {sepComma, sepSpace, "SEK"},
	"sv-se": {sepComma, sepSpace, "SEK"},
	"nb":    {sepComma, sepSpace, "NOK"},
	"nb-no": {sepComma, sepSpace, "NOK"},
	"no":    {sepComma, sepSpace, "NOK"},
	"no-no": {sepComma, sepSpace, "NOK"},
	"fi":    {sepComma, sepSpace, "EUR"},
	"fi-fi": {sepComma, sepSpace, "EUR"},
	"cs":    {sepComma, sepSpace, "CZK"},
	"cs-cz": {sepComma, sepSpace, "CZK"},
	"hu":    {sepComma, sepSpace, "HUF"},
	"hu-hu": {sepComma, sepSpace, "HUF"},
	"bg":    {sepComma, sepSpace, "BGN"},
	"bg-bg": {sepComma, sepSpace, "BGN"},

	// Swiss (dot decimal, apostrophe grouping)
	"de-ch": {sepDot, sepApostrophe, "CHF"},
	"fr-ch": {sepDot, sepApostrophe, "CHF"},
	"it-ch": {sepDot, sepApostrophe, "CHF"},

	// Arabic locales
	"ar":    {sepArabicDec, sepArabicGrp, ""},
	"ar-sa": {sepArabicDec, sepArabicGrp, "SAR"},
	"ar-ae": {sepArabicDec, sepArabicGrp, "AED"},
	"ar-eg": {sepArabicDec, sepArabicGrp, "EGP"},
	"ar-kw": {sepArabicDec, sepArabicGrp, "KWD"},
	"ar-qa": {sepArabicDec, sepArabicGrp, "QAR"},
	"ar-bh": {sepArabicDec, sepArabicGrp, "BHD"},
	"ar-om": {sepArabicDec, sepArabicGrp, "OMR"},
}

type resolvedOptions struct {
	numCfg               numberConfig
	limits               Limits
	hintCode             string
	hintRaw              string
	hintCandidates       []string
	localeCurrency       string
	allowCurrencyless    bool
	allowAccountingParen bool
}

func resolveOptions(opts Options) (resolvedOptions, error) {
	lim, err := opts.Limits.normalized()
	if err != nil {
		return resolvedOptions{}, err
	}

	if opts.HeuristicMode > HeuristicGroupThree {
		return resolvedOptions{}, &OptionError{
			Option: "HeuristicMode",
			Reason: "unsupported heuristic mode",
			Err:    ErrUnsupportedOption,
		}
	}

	var locDec, locGrp sepKind
	var locCur string
	if strings.TrimSpace(opts.Locale) != "" {
		norm := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(opts.Locale), "_", "-"))
		lf, ok := localeTable[norm]
		if !ok {
			// Try region fallback if language-region is recognized.
			parts := strings.Split(norm, "-")
			if len(parts) >= 2 {
				base, okBase := localeTable[parts[0]]
				region := strings.ToUpper(parts[len(parts)-1])
				if cur, okReg := localeRegionCurrency[region]; okBase && okReg {
					lf = localeFormat{decSep: base.decSep, grpSep: base.grpSep, currency: cur}
					ok = true
				}
			}
		}
		if !ok {
			return resolvedOptions{}, &OptionError{
				Option: "Locale",
				Reason: "unsupported locale",
				Err:    ErrUnsupportedOption,
			}
		}
		locDec = lf.decSep
		locGrp = lf.grpSep
		locCur = lf.currency
	}

	var expDec, expGrp sepKind
	if opts.DecimalSeparator != "" {
		r, w := utf8.DecodeRuneInString(opts.DecimalSeparator)
		if w != len(opts.DecimalSeparator) {
			return resolvedOptions{}, &OptionError{
				Option: "DecimalSeparator",
				Reason: "must be a single separator character",
				Err:    ErrUnsupportedOption,
			}
		}
		sk := classifySep(r)
		if sk != sepDot && sk != sepComma && sk != sepArabicDec {
			return resolvedOptions{}, &OptionError{
				Option: "DecimalSeparator",
				Reason: "unsupported decimal separator",
				Err:    ErrUnsupportedOption,
			}
		}
		expDec = sk
	}

	if opts.GroupingSeparator != "" {
		r, w := utf8.DecodeRuneInString(opts.GroupingSeparator)
		if w != len(opts.GroupingSeparator) {
			return resolvedOptions{}, &OptionError{
				Option: "GroupingSeparator",
				Reason: "must be a single separator character",
				Err:    ErrUnsupportedOption,
			}
		}
		sk := classifySep(r)
		if sk == sepNone || sk == sepArabicDec {
			return resolvedOptions{}, &OptionError{
				Option: "GroupingSeparator",
				Reason: "unsupported grouping separator",
				Err:    ErrUnsupportedOption,
			}
		}
		expGrp = sk
	}

	// Detect conflicting separator options.
	if expDec != sepNone && expGrp != sepNone && expDec == expGrp {
		return resolvedOptions{}, &OptionError{
			Option: "DecimalSeparator/GroupingSeparator",
			Reason: "decimal and grouping separators cannot be identical",
			Err:    ErrConflictingOptions,
		}
	}
	if locDec != sepNone && expDec != sepNone && expGrp == sepNone && expDec == locGrp {
		return resolvedOptions{}, &OptionError{
			Option: "Locale/DecimalSeparator",
			Reason: "explicit decimal separator conflicts with locale grouping separator",
			Err:    ErrConflictingOptions,
		}
	}
	if locGrp != sepNone && expGrp != sepNone && expDec == sepNone && expGrp == locDec {
		return resolvedOptions{}, &OptionError{
			Option: "Locale/GroupingSeparator",
			Reason: "explicit grouping separator conflicts with locale decimal separator",
			Err:    ErrConflictingOptions,
		}
	}

	finalDec := locDec
	if expDec != sepNone {
		finalDec = expDec
	}
	finalGrp := locGrp
	if expGrp != sepNone {
		finalGrp = expGrp
	}

	hintCode, hintRaw, hintCands, err := resolveCurrencyHint(opts.CurrencyHint, lim.MaxCurrencyLen)
	if err != nil {
		return resolvedOptions{}, err
	}

	return resolvedOptions{
		numCfg: numberConfig{
			decSep:    finalDec,
			grpSep:    finalGrp,
			strict:    opts.StrictFormatting,
			heuristic: opts.HeuristicMode,
			maxDigits: lim.MaxDigits,
			maxScale:  lim.MaxScale,
		},
		limits:               lim,
		hintCode:             hintCode,
		hintRaw:              hintRaw,
		hintCandidates:       hintCands,
		localeCurrency:       locCur,
		allowCurrencyless:    opts.AllowCurrencyless,
		allowAccountingParen: opts.AllowAccountingParens,
	}, nil
}
