package domain

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// minSearchLength is the number of letters and digits under which a search says too little.
const minSearchLength = 2

// SearchTerms are the words looked for, folded.
type SearchTerms []string

// NewSearchTerms reads what a person typed.
func NewSearchTerms(typed string) (SearchTerms, error) {
	terms := searchWords(typed)
	if utf8.RuneCountInString(strings.Join(terms, "")) < minSearchLength {
		return nil, Invalid("a search needs two letters or digits")
	}
	return terms, nil
}

// Match tells whether each term starts a word of one of the texts, or is the plural of one.
func (t SearchTerms) Match(texts ...string) bool {
	words := searchWords(strings.Join(texts, " "))
	for _, term := range t {
		one := term
		if len(term) > 3 && (strings.HasSuffix(term, "s") || strings.HasSuffix(term, "x")) {
			one = term[:len(term)-1]
		}
		if !slices.ContainsFunc(words, func(w string) bool { return w == one || strings.HasPrefix(w, term) }) {
			return false
		}
	}
	return true
}

func searchWords(text string) []string {
	return strings.FieldsFunc(Fold(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
