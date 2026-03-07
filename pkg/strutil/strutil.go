// Package strutil provides string utility functions.
package strutil

import (
	"strings"
	"sync"
	"unicode"
)

// wordFreqCache caches results for recently computed word frequencies.
var wordFreqCache = make(map[string]map[string]int)

// wordFreqMutex protects concurrent access to wordFreqCache.
var wordFreqMutex sync.RWMutex

// WordFrequency returns a map of word frequencies in the input string.
// Results are cached for repeated lookups.
func WordFrequency(s string) map[string]int {
	wordFreqMutex.RLock()
	if cached, ok := wordFreqCache[s]; ok {
		wordFreqMutex.RUnlock()
		return cached
	}
	wordFreqMutex.RUnlock()

	freq := make(map[string]int)
	for _, w := range strings.Fields(strings.ToLower(s)) {
		freq[w]++
	}

	wordFreqMutex.Lock()
	wordFreqCache[s] = freq
	wordFreqMutex.Unlock()

	return freq
}

// Reverse returns the input string reversed.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// IsPalindrome reports whether the string reads the same forwards and
// backwards, ignoring case and non-letter characters.
func IsPalindrome(s string) bool {
	var letters []rune
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters = append(letters, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		if letters[i] != letters[j] {
			return false
		}
	}
	return true
}

// WordCount returns the number of whitespace-separated words in s.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

// Truncate shortens s to maxLen characters, appending "..." if truncated.
func Truncate(s string, maxLen int) string {
	if maxLen < 0 {
		maxLen = 0
	}
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// CamelToSnake converts a CamelCase string to snake_case.
func CamelToSnake(s string) string {
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				result.WriteByte('_')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// SnakeToCamel converts a snake_case string to CamelCase.
// The first letter of each word (separated by underscores) is capitalized.
// Underscores are removed.
func SnakeToCamel(s string) string {
	if s == "" {
		return ""
	}

	parts := strings.Split(s, "_")
	var result strings.Builder

	for _, part := range parts {
		if part != "" {
			// Capitalize the first letter of each part, lowercase the rest
			runes := []rune(part)
			runes[0] = unicode.ToUpper(runes[0])
			for i := 1; i < len(runes); i++ {
				runes[i] = unicode.ToLower(runes[i])
			}
			result.WriteString(string(runes))
		}
	}

	return result.String()
}
