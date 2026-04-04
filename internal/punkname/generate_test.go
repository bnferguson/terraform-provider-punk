package punkname

import (
	"slices"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	tests := []struct {
		name   string
		length int
		sep    string
		want   [][]string // expected word list per position
	}{
		{"single word", 1, " ", [][]string{nouns}},
		{"two words", 2, " ", [][]string{adjectives, nouns}},
		{"three words", 3, " ", [][]string{adverbs, adjectives, nouns}},
		{"four words", 4, " ", [][]string{adverbs, adverbs, adjectives, nouns}},
		{"zero clamps to one", 0, " ", [][]string{nouns}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name := Generate(tt.length, tt.sep)
			parts := strings.Split(name, tt.sep)
			if len(parts) != len(tt.want) {
				t.Fatalf("got %d words, want %d: %q", len(parts), len(tt.want), name)
			}
			for i, list := range tt.want {
				assertInList(t, parts[i], list)
			}
		})
	}
}

func TestGenerate_CustomSeparator(t *testing.T) {
	name := Generate(2, "-")
	if !strings.Contains(name, "-") {
		t.Errorf("expected hyphen separator, got %q", name)
	}
	if strings.Contains(name, " ") {
		t.Errorf("unexpected space in %q", name)
	}
}

func assertInList(t *testing.T, word string, list []string) {
	t.Helper()
	if !slices.Contains(list, word) {
		t.Errorf("word %q not found in list", word)
	}
}
