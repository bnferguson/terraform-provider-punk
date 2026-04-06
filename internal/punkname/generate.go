package punkname

import (
	"math/rand/v2"
	"strings"
)

// Generate returns a random punk band name with the given number of words,
// joined by separator. All words are lowercase.
//
// Word count mapping:
//   - 1 word:  noun
//   - 2 words: adjective + noun
//   - 3 words: adverb + adjective + noun
//   - 4+ words: (length-2) adverbs + adjective + noun
func Generate(length int, separator string) string {
	if length < 1 {
		length = 1
	}

	parts := make([]string, 0, length)

	// range over negative is zero iterations (Go 1.22+)
	for range length - 2 {
		parts = append(parts, adverbs[rand.IntN(len(adverbs))])
	}

	if length >= 2 {
		parts = append(parts, adjectives[rand.IntN(len(adjectives))])
	}

	parts = append(parts, nouns[rand.IntN(len(nouns))])

	return strings.Join(parts, separator)
}
