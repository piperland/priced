package priced

// Currency data tables derived from:
//   - ISO 4217 Maintenance Agency (SIX Financial Information), List One:
//     Active circulating currency codes (2026 edition).
//   - Unicode CLDR v46 currency symbol and narrow/standard symbol data
//     (Unicode License v3).
//
// See docs/CURRENCY_PROVENANCE.md for upstream references, licensing, and
// update procedure.

// iso4217Active lists active ISO 4217 alphabetic currency codes.
var iso4217Active = map[string]struct{}{
	"AED": {}, "AFN": {}, "ALL": {}, "AMD": {}, "ANG": {}, "AOA": {}, "ARS": {}, "AUD": {},
	"AWG": {}, "AZN": {}, "BAM": {}, "BBD": {}, "BDT": {}, "BGN": {}, "BHD": {}, "BIF": {},
	"BMD": {}, "BND": {}, "BOB": {}, "BRL": {}, "BSD": {}, "BTN": {}, "BWP": {}, "BYN": {},
	"BZD": {}, "CAD": {}, "CDF": {}, "CHF": {}, "CLP": {}, "CNY": {}, "COP": {}, "CRC": {},
	"CUP": {}, "CVE": {}, "CZK": {}, "DJF": {}, "DKK": {}, "DOP": {}, "DZD": {}, "EGP": {},
	"ERN": {}, "ETB": {}, "EUR": {}, "FJD": {}, "FKP": {}, "GBP": {}, "GEL": {}, "GHS": {},
	"GIP": {}, "GMD": {}, "GNF": {}, "GTQ": {}, "GYD": {}, "HKD": {}, "HNL": {}, "HTG": {},
	"HUF": {}, "IDR": {}, "ILS": {}, "INR": {}, "IQD": {}, "IRR": {}, "ISK": {}, "JMD": {},
	"JOD": {}, "JPY": {}, "KES": {}, "KGS": {}, "KHR": {}, "KMF": {}, "KPW": {}, "KRW": {},
	"KWD": {}, "KYD": {}, "KZT": {}, "LAK": {}, "LBP": {}, "LKR": {}, "LRD": {}, "LSL": {},
	"LYD": {}, "MAD": {}, "MDL": {}, "MGA": {}, "MKD": {}, "MMK": {}, "MNT": {}, "MOP": {},
	"MRU": {}, "MUR": {}, "MVR": {}, "MWK": {}, "MXN": {}, "MYR": {}, "MZN": {}, "NAD": {},
	"NGN": {}, "NIO": {}, "NOK": {}, "NPR": {}, "NZD": {}, "OMR": {}, "PAB": {}, "PEN": {},
	"PGK": {}, "PHP": {}, "PKR": {}, "PLN": {}, "PYG": {}, "QAR": {}, "RON": {}, "RSD": {},
	"RUB": {}, "RWF": {}, "SAR": {}, "SBD": {}, "SCR": {}, "SDG": {}, "SEK": {}, "SGD": {},
	"SHP": {}, "SLE": {}, "SOS": {}, "SRD": {}, "SSP": {}, "STN": {}, "SYP": {}, "SZL": {},
	"THB": {}, "TJS": {}, "TMT": {}, "TND": {}, "TOP": {}, "TRY": {}, "TTD": {}, "TWD": {},
	"TZS": {}, "UAH": {}, "UGX": {}, "USD": {}, "UYU": {}, "UZS": {}, "VES": {}, "VND": {},
	"VUV": {}, "WST": {}, "XAF": {}, "XCD": {}, "XCG": {}, "XDR": {}, "XOF": {}, "XPF": {},
	"YER": {}, "ZAR": {}, "ZMW": {}, "ZWG": {},
}

type currencySymbolDef struct {
	token      string
	codes      []string // sorted ISO 4217 codes; len == 1 => unambiguous, len > 1 => ambiguous
	isISOCode  bool
	needLeftB  bool // requires non-letter before token
	needRightB bool // requires non-letter after token
}

var (
	dollarCandidates = []string{
		"ARS", "AUD", "BBD", "BMD", "BND", "BSD", "BZD", "CAD", "CLP", "COP",
		"CUP", "FJD", "GYD", "HKD", "JMD", "KYD", "LRD", "MXN", "NAD", "NZD",
		"SBD", "SGD", "SRD", "TTD", "TWD", "USD", "UYU", "XCD",
	}
	yenYuanCandidates = []string{"CNY", "JPY"}
	poundCandidates   = []string{"EGP", "FKP", "GBP", "GIP", "LBP", "SDG", "SHP", "SSP", "SYP"}
	kronaCandidates   = []string{"DKK", "ISK", "NOK", "SEK"}
	rupeeCandidates   = []string{"INR", "LKR", "MUR", "NPR", "PKR", "SCR"}
	francCandidates   = []string{"CHF", "XAF", "XOF", "XPF"}
)

// currencySymbolTable lists recognized non-ISO currency symbols and
// region-qualified currency prefixes/suffixes.
var currencySymbolTable = []currencySymbolDef{
	// Unambiguous single-character Unicode currency symbols
	{token: "€", codes: []string{"EUR"}},
	{token: "₹", codes: []string{"INR"}},
	{token: "₩", codes: []string{"KRW"}},
	{token: "￦", codes: []string{"KRW"}},
	{token: "₽", codes: []string{"RUB"}},
	{token: "₺", codes: []string{"TRY"}},
	{token: "₫", codes: []string{"VND"}},
	{token: "₪", codes: []string{"ILS"}},
	{token: "₱", codes: []string{"PHP"}},
	{token: "฿", codes: []string{"THB"}},
	{token: "₦", codes: []string{"NGN"}},
	{token: "₴", codes: []string{"UAH"}},
	{token: "₡", codes: []string{"CRC"}},
	{token: "₵", codes: []string{"GHS"}},
	{token: "₸", codes: []string{"KZT"}},
	{token: "₼", codes: []string{"AZN"}},
	{token: "₾", codes: []string{"GEL"}},
	{token: "֏", codes: []string{"AMD"}},
	{token: "₮", codes: []string{"MNT"}},
	{token: "₲", codes: []string{"PYG"}},
	{token: "₭", codes: []string{"LAK"}},
	{token: "៛", codes: []string{"KHR"}},
	{token: "৳", codes: []string{"BDT"}},
	{token: "؋", codes: []string{"AFN"}},

	// Unambiguous qualified dollar / yen / pound / peso symbols
	{token: "US$", codes: []string{"USD"}, needLeftB: true},
	{token: "CA$", codes: []string{"CAD"}, needLeftB: true},
	{token: "C$", codes: []string{"CAD"}, needLeftB: true},
	{token: "AU$", codes: []string{"AUD"}, needLeftB: true},
	{token: "A$", codes: []string{"AUD"}, needLeftB: true},
	{token: "NZ$", codes: []string{"NZD"}, needLeftB: true},
	{token: "HK$", codes: []string{"HKD"}, needLeftB: true},
	{token: "SG$", codes: []string{"SGD"}, needLeftB: true},
	{token: "S$", codes: []string{"SGD"}, needLeftB: true},
	{token: "NT$", codes: []string{"TWD"}, needLeftB: true},
	{token: "MX$", codes: []string{"MXN"}, needLeftB: true},
	{token: "R$", codes: []string{"BRL"}, needLeftB: true},
	{token: "AR$", codes: []string{"ARS"}, needLeftB: true},
	{token: "CL$", codes: []string{"CLP"}, needLeftB: true},
	{token: "CO$", codes: []string{"COP"}, needLeftB: true},
	{token: "RD$", codes: []string{"DOP"}, needLeftB: true},
	{token: "TT$", codes: []string{"TTD"}, needLeftB: true},
	{token: "Bds$", codes: []string{"BBD"}, needLeftB: true},
	{token: "BZ$", codes: []string{"BZD"}, needLeftB: true},
	{token: "J$", codes: []string{"JMD"}, needLeftB: true},
	{token: "N$", codes: []string{"NAD"}, needLeftB: true},
	{token: "MOP$", codes: []string{"MOP"}, needLeftB: true},
	{token: "CN¥", codes: []string{"CNY"}, needLeftB: true},
	{token: "JP¥", codes: []string{"JPY"}, needLeftB: true},
	{token: "GH₵", codes: []string{"GHS"}, needLeftB: true},
	{token: "S/.", codes: []string{"PEN"}, needLeftB: true, needRightB: true},
	{token: "$U", codes: []string{"UYU"}, needRightB: true},

	// Unambiguous localized abbreviations
	{token: "zł", codes: []string{"PLN"}, needLeftB: true, needRightB: true},
	{token: "Zł", codes: []string{"PLN"}, needLeftB: true, needRightB: true},
	{token: "ZŁ", codes: []string{"PLN"}, needLeftB: true, needRightB: true},
	{token: "Kč", codes: []string{"CZK"}, needLeftB: true, needRightB: true},
	{token: "TL", codes: []string{"TRY"}, needLeftB: true, needRightB: true},
	{token: "Rp", codes: []string{"IDR"}, needLeftB: true, needRightB: true},
	{token: "Rp.", codes: []string{"IDR"}, needLeftB: true, needRightB: true},
	{token: "RM", codes: []string{"MYR"}, needLeftB: true, needRightB: true},
	{token: "Ft", codes: []string{"HUF"}, needLeftB: true, needRightB: true},
	{token: "lei", codes: []string{"RON"}, needLeftB: true, needRightB: true},
	{token: "руб.", codes: []string{"RUB"}, needLeftB: true, needRightB: true},
	{token: "руб", codes: []string{"RUB"}, needLeftB: true, needRightB: true},
	{token: "грн.", codes: []string{"UAH"}, needLeftB: true, needRightB: true},
	{token: "грн", codes: []string{"UAH"}, needLeftB: true, needRightB: true},
	{token: "лв.", codes: []string{"BGN"}, needLeftB: true, needRightB: true},
	{token: "лв", codes: []string{"BGN"}, needLeftB: true, needRightB: true},
	{token: "د.إ.", codes: []string{"AED"}, needLeftB: true, needRightB: true},
	{token: "د.إ", codes: []string{"AED"}, needLeftB: true, needRightB: true},
	{token: "ر.س.", codes: []string{"SAR"}, needLeftB: true, needRightB: true},
	{token: "ر.س", codes: []string{"SAR"}, needLeftB: true, needRightB: true},
	{token: "د.ك.", codes: []string{"KWD"}, needLeftB: true, needRightB: true},
	{token: "د.ك", codes: []string{"KWD"}, needLeftB: true, needRightB: true},
	{token: "ر.ق.", codes: []string{"QAR"}, needLeftB: true, needRightB: true},
	{token: "ر.ق", codes: []string{"QAR"}, needLeftB: true, needRightB: true},
	{token: "د.ب.", codes: []string{"BHD"}, needLeftB: true, needRightB: true},
	{token: "د.ب", codes: []string{"BHD"}, needLeftB: true, needRightB: true},
	{token: "ر.ع.", codes: []string{"OMR"}, needLeftB: true, needRightB: true},
	{token: "ر.ع", codes: []string{"OMR"}, needLeftB: true, needRightB: true},
	{token: "ج.م.", codes: []string{"EGP"}, needLeftB: true, needRightB: true},
	{token: "ج.م", codes: []string{"EGP"}, needLeftB: true, needRightB: true},

	// Ambiguous currency symbols (must not silently resolve to a single ISO code)
	{token: "$", codes: dollarCandidates},
	{token: "＄", codes: dollarCandidates},
	{token: "¥", codes: yenYuanCandidates},
	{token: "￥", codes: yenYuanCandidates},
	{token: "£", codes: poundCandidates},
	{token: "￡", codes: poundCandidates},
	{token: "kr.", codes: kronaCandidates, needLeftB: true, needRightB: true},
	{token: "kr", codes: kronaCandidates, needLeftB: true, needRightB: true},
	{token: "Kr.", codes: kronaCandidates, needLeftB: true, needRightB: true},
	{token: "Kr", codes: kronaCandidates, needLeftB: true, needRightB: true},
	{token: "KR", codes: kronaCandidates, needLeftB: true, needRightB: true},
	{token: "Rs.", codes: rupeeCandidates, needLeftB: true, needRightB: true},
	{token: "Rs", codes: rupeeCandidates, needLeftB: true, needRightB: true},
	{token: "RS.", codes: rupeeCandidates, needLeftB: true, needRightB: true},
	{token: "RS", codes: rupeeCandidates, needLeftB: true, needRightB: true},
	{token: "₨", codes: rupeeCandidates},
	{token: "Fr.", codes: francCandidates, needLeftB: true, needRightB: true},
	{token: "Fr", codes: francCandidates, needLeftB: true, needRightB: true},
}

// localeCurrencyMap maps common BCP-47 region subtags to their default ISO 4217 currency.
var localeRegionCurrency = map[string]string{
	"US": "USD", "CA": "CAD", "AU": "AUD", "NZ": "NZD", "SG": "SGD", "HK": "HKD",
	"TW": "TWD", "MX": "MXN", "GB": "GBP", "UK": "GBP", "IN": "INR", "JP": "JPY",
	"CN": "CNY", "CH": "CHF", "DE": "EUR", "FR": "EUR", "ES": "EUR", "IT": "EUR",
	"NL": "EUR", "BE": "EUR", "AT": "EUR", "PT": "EUR", "IE": "EUR", "FI": "EUR",
	"GR": "EUR", "PL": "PLN", "SE": "SEK", "NO": "NOK", "DK": "DKK", "IS": "ISK",
	"BR": "BRL", "RU": "RUB", "KR": "KRW", "TR": "TRY", "ZA": "ZAR", "AE": "AED",
	"SA": "SAR", "IL": "ILS", "TH": "THB", "ID": "IDR", "MY": "MYR", "PH": "PHP",
	"VN": "VND", "CZ": "CZK", "HU": "HUF", "RO": "RON", "BG": "BGN", "UA": "UAH",
	"AR": "ARS", "CL": "CLP", "CO": "COP", "PE": "PEN", "EG": "EGP", "NG": "NGN",
	"PK": "PKR", "BD": "BDT", "LK": "LKR", "NP": "NPR", "KW": "KWD", "BH": "BHD",
	"OM": "OMR", "QA": "QAR",
}
