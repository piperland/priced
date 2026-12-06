package priced

import (
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type currencyTrieNode struct {
	children map[byte]*currencyTrieNode
	entry    *currencySymbolDef
}

var (
	currencyTrieRoot *currencyTrieNode
	currencyByToken  map[string]*currencySymbolDef
)

func init() {
	currencyTrieRoot = &currencyTrieNode{}
	currencyByToken = make(map[string]*currencySymbolDef, len(iso4217Active)+len(currencySymbolTable))

	addEntry := func(def *currencySymbolDef) {
		node := currencyTrieRoot
		for i := 0; i < len(def.token); i++ {
			b := def.token[i]
			if node.children == nil {
				node.children = make(map[byte]*currencyTrieNode, 2)
			}
			next, ok := node.children[b]
			if !ok {
				next = &currencyTrieNode{}
				node.children[b] = next
			}
			node = next
		}
		node.entry = def
		currencyByToken[def.token] = def
	}

	// Add all active ISO 4217 codes (exact uppercase, strict letter boundaries).
	for code := range iso4217Active {
		def := &currencySymbolDef{
			token:      code,
			codes:      []string{code},
			isISOCode:  true,
			needLeftB:  true,
			needRightB: true,
		}
		addEntry(def)
	}

	// Add all recognized currency symbols and localized abbreviations.
	for i := range currencySymbolTable {
		def := &currencySymbolTable[i]
		addEntry(def)
	}
}

// currencyMatch represents a matched currency token at [start, end) in the input.
type currencyMatch struct {
	def   *currencySymbolDef
	start int
	end   int
	raw   string
}

// matchCurrencyAt attempts a longest-match currency token starting at byte offset pos.
// maxLen bounds the matched byte length.
func matchCurrencyAt(text string, pos int, maxLen int) (currencyMatch, bool) {
	if pos < 0 || pos >= len(text) {
		return currencyMatch{}, false
	}

	node := currencyTrieRoot
	var bestDef *currencySymbolDef
	bestEnd := -1

	limit := len(text)
	if maxLen > 0 && maxLen < limit-pos {
		limit = pos + maxLen
	}

	for i := pos; i < limit; i++ {
		if node.children == nil {
			break
		}
		next, ok := node.children[text[i]]
		if !ok {
			break
		}
		node = next
		if node.entry != nil {
			end := i + 1
			if validCurrencyBoundaries(text, pos, end, node.entry) {
				bestDef = node.entry
				bestEnd = end
			}
		}
	}

	if bestDef == nil {
		return currencyMatch{}, false
	}
	return currencyMatch{
		def:   bestDef,
		start: pos,
		end:   bestEnd,
		raw:   text[pos:bestEnd],
	}, true
}

func validCurrencyBoundaries(text string, start, end int, def *currencySymbolDef) bool {
	if def.needLeftB && start > 0 {
		r, _ := utf8.DecodeLastRuneInString(text[:start])
		if unicode.IsLetter(r) {
			return false
		}
	}
	if def.needRightB && end < len(text) {
		r, _ := utf8.DecodeRuneInString(text[end:])
		if unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

// resolveCurrencyHint validates and resolves a caller-supplied CurrencyHint.
// Returns (resolvedISOCode, rawToken, candidates, error).
func resolveCurrencyHint(hint string, maxLen int) (string, string, []string, error) {
	h := strings.TrimSpace(hint)
	if h == "" {
		return "", "", nil, nil
	}
	if maxLen > 0 && len(h) > maxLen {
		return "", "", nil, &LimitError{Resource: "currency_hint", Limit: maxLen, Actual: len(h)}
	}
	// Exact uppercase ISO 4217 code check (also accept lowercase ISO code in explicit hint).
	upper := strings.ToUpper(h)
	if len(upper) == 3 {
		if _, ok := iso4217Active[upper]; ok {
			return upper, upper, []string{upper}, nil
		}
	}
	if def, ok := currencyByToken[h]; ok {
		if len(def.codes) == 1 {
			return def.codes[0], def.token, slices.Clone(def.codes), nil
		}
		return "", def.token, slices.Clone(def.codes), nil
	}
	return "", "", nil, &OptionError{
		Option: "CurrencyHint",
		Reason: "unrecognized currency code or symbol",
		Err:    ErrUnsupportedOption,
	}
}

// IsSupportedCurrencyCode reports whether code is a recognized active ISO 4217 currency code.
func IsSupportedCurrencyCode(code string) bool {
	_, ok := iso4217Active[code]
	return ok
}

// SupportedCurrencyCodes returns a sorted slice of all supported ISO 4217 currency codes.
func SupportedCurrencyCodes() []string {
	codes := make([]string, 0, len(iso4217Active))
	for c := range iso4217Active {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	return codes
}

// LookupCurrencySymbol returns the sorted ISO 4217 candidate codes for a
// recognized currency symbol or code, and whether the token is recognized.
func LookupCurrencySymbol(token string) ([]string, bool) {
	def, ok := currencyByToken[token]
	if !ok {
		return nil, false
	}
	return slices.Clone(def.codes), true
}

// resolveCurrencyWithContext resolves a matched currency token using optional
// currency hint and locale currency context without ever silently guessing.
func currenciesCompatible(a, b []string) bool {
	for _, ca := range a {
		if slices.Contains(b, ca) {
			return true
		}
	}
	return false
}

func resolveCurrencyWithContext(
	def *currencySymbolDef,
	hintCode string,
	hintCandidates []string,
	localeCurrency string,
) (code string, ambiguous bool, candidates []string, err error) {
	if def == nil {
		if hintCode != "" {
			return hintCode, false, []string{hintCode}, nil
		}
		return "", false, nil, nil
	}

	// If a caller supplied CurrencyHint, verify it does not contradict the
	// explicit currency observed in the source text.
	if hintCode != "" {
		if !slices.Contains(def.codes, hintCode) {
			return "", false, nil, &OptionError{
				Option: "CurrencyHint",
				Reason: "currency hint conflicts with explicit currency in input",
				Err:    ErrConflictingOptions,
			}
		}
		return hintCode, false, []string{hintCode}, nil
	}
	if len(hintCandidates) > 0 && !currenciesCompatible(def.codes, hintCandidates) {
		return "", false, nil, &OptionError{
			Option: "CurrencyHint",
			Reason: "currency hint conflicts with explicit currency in input",
			Err:    ErrConflictingOptions,
		}
	}

	if len(def.codes) == 1 {
		return def.codes[0], false, slices.Clone(def.codes), nil
	}

	// Check if locale region currency is one of the valid candidates.
	if localeCurrency != "" && slices.Contains(def.codes, localeCurrency) {
		return localeCurrency, false, []string{localeCurrency}, nil
	}

	return "", true, slices.Clone(def.codes), nil
}
