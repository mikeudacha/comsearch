package words

import (
	"strings"
	"unicode"

	"github.com/kljensen/snowball"
)

var stopWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "but": true,
	"is": true, "are": true, "was": true, "were": true, "be": true, "been": true,
	"being": true, "have": true, "has": true, "had": true, "do": true, "does": true,
	"did": true, "will": true, "would": true, "could": true, "should": true,
	"may": true, "might": true, "must": true, "shall": true, "can": true,
	"of": true, "at": true, "by": true, "for": true, "with": true, "about": true,
	"to": true, "from": true, "in": true, "on": true, "into": true, "through": true,
	"it": true, "its": true, "this": true, "that": true, "these": true, "those": true,
	"i": true, "you": true, "he": true, "she": true, "we": true, "they": true,
	"me": true, "him": true, "her": true, "us": true, "them": true,
	"my": true, "your": true, "his": true, "our": true, "their": true,
	"what": true, "which": true, "who": true, "whom": true, "whose": true,
	"when": true, "where": true, "why": true, "how": true,
	"all": true, "each": true, "every": true, "both": true, "few": true,
	"more": true, "most": true, "other": true, "some": true, "such": true,
	"no": true, "nor": true, "not": true, "only": true, "own": true, "same": true,
	"so": true, "than": true, "too": true, "very": true, "just": true,
	"as": true, "if": true, "then": true, "because": true, "while": true,
}

func Norm(phrase string) []string {
	phrase = strings.ToLower(phrase)

	var tokens []string
	var current strings.Builder

	for _, r := range phrase {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current.WriteRune(r)
		} else if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	seen := make(map[string]bool)
	var result []string

	for _, token := range tokens {
		if len(token) < 2 {
			continue
		}
		if stopWords[token] {
			continue
		}

		stemmed, err := snowball.Stem(token, "english", false)
		if err != nil {
			stemmed = token
		}

		if stemmed == "" || seen[stemmed] {
			continue
		}
		seen[stemmed] = true
		result = append(result, stemmed)
	}

	return result
}
