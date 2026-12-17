package utils

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRandomStringLengthAndAlphabet(t *testing.T) {
	for _, n := range []int{0, 1, 7, 16, 32, 64} {
		s := RandomString(n)
		assert.Len(t, s, n)
		for _, r := range s {
			assert.True(t, strings.ContainsRune(string(characterRunes), r), "unexpected rune %q", r)
		}
	}
}

func TestRandomStringUnique(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 10000; i++ {
		s := RandomString(32)
		assert.False(t, seen[s], "duplicate secret")
		seen[s] = true
	}
}

func TestRandomStringUsesWholeAlphabet(t *testing.T) {
	seen := make(map[rune]bool)
	for _, r := range RandomString(5000) {
		seen[r] = true
	}
	assert.Len(t, seen, len(characterRunes))
}

func TestNewSHA256HashFormatAndUnique(t *testing.T) {
	hexRe := regexp.MustCompile(`^[0-9a-f]{64}$`)
	seen := make(map[string]bool)
	for i := 0; i < 10000; i++ {
		h := NewSHA256Hash()
		assert.Regexp(t, hexRe, h)
		assert.False(t, seen[h], "duplicate key")
		seen[h] = true
	}
}

func TestRandomIndependentOfTime(t *testing.T) {
	// back-to-back calls share the same clock tick and must still differ
	assert.NotEqual(t, RandomString(32), RandomString(32))
	assert.NotEqual(t, NewSHA256Hash(), NewSHA256Hash())
}
