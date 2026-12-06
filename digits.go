package priced

// digitScript identifies the Unicode decimal digit system used in a numeric token.
type digitScript uint8

const (
	scriptNone digitScript = iota
	scriptASCII
	scriptFullWidth
	scriptArabicIndic
	scriptExtArabicIndic
	scriptDevanagari
	scriptBengali
)

// decodeDigit maps a supported Unicode decimal digit rune to its ASCII digit
// ('0'..'9') and script identifier.
func decodeDigit(r rune) (byte, digitScript, bool) {
	switch {
	case r >= '0' && r <= '9':
		return byte(r), scriptASCII, true
	case r >= '\uFF10' && r <= '\uFF19': // Full-width ０-９
		return byte('0' + (r - '\uFF10')), scriptFullWidth, true
	case r >= '\u0660' && r <= '\u0669': // Arabic-Indic ٠-٩
		return byte('0' + (r - '\u0660')), scriptArabicIndic, true
	case r >= '\u06F0' && r <= '\u06F9': // Extended Arabic-Indic / Persian ۰-۹
		return byte('0' + (r - '\u06F0')), scriptExtArabicIndic, true
	case r >= '\u0966' && r <= '\u096F': // Devanagari ०-९
		return byte('0' + (r - '\u0966')), scriptDevanagari, true
	case r >= '\u09E6' && r <= '\u09EF': // Bengali ০-৯
		return byte('0' + (r - '\u09E6')), scriptBengali, true
	default:
		return 0, scriptNone, false
	}
}

// sepKind classifies recognized numeric separator runes.
type sepKind uint8

const (
	sepNone sepKind = iota
	sepDot
	sepComma
	sepArabicDec
	sepArabicGrp
	sepSpace
	sepApostrophe
)

func classifySep(r rune) sepKind {
	switch r {
	case '.', '\uFF0E': // ASCII dot, full-width full stop
		return sepDot
	case ',', '\uFF0C': // ASCII comma, full-width comma
		return sepComma
	case '\u066B': // Arabic decimal separator ٫
		return sepArabicDec
	case '\u066C': // Arabic thousands separator ٬
		return sepArabicGrp
	case ' ', '\u00A0', '\u202F', '\u2009', '\u2007': // space, NBSP, NNBSP, thin space, figure space
		return sepSpace
	case '\'', '\u2019', '\u02BC': // ASCII apostrophe, right single quote, modifier apostrophe
		return sepApostrophe
	default:
		return sepNone
	}
}

func isMinusRune(r rune) bool {
	return r == '-' || r == '\u2212' || r == '\uFF0D'
}

func isPlusRune(r rune) bool {
	return r == '+' || r == '\uFF0B'
}

// isInlineSpace reports whether r is horizontal whitespace or directional
// formatting mark that may separate a currency token and numeric amount.
func isInlineSpace(r rune) bool {
	switch r {
	case ' ', '\t', '\u00A0', '\u202F', '\u2009', '\u2007', '\u200E', '\u200F':
		return true
	default:
		return false
	}
}

// isRangeDash reports whether r is a dash commonly used in price ranges (e.g. "€10–€20").
func isRangeDash(r rune) bool {
	return r == '-' || r == '\u2013' || r == '\u2014' || r == '\u2212' || r == '~'
}
