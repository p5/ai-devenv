package strutil

import (
	"strings"
	"sync"
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"hello", "olleh"},
		{"", ""},
		{"a", "a"},
		{"ab", "ba"},
		{"racecar", "racecar"},
	}
	for _, tt := range tests {
		got := Reverse(tt.input)
		if got != tt.want {
			t.Errorf("Reverse(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"racecar", true},
		{"hello", false},
		{"A man a plan a canal Panama", true},
		{"", true},
		{"Was it a car or a cat I saw?", true},
		{"not a palindrome", false},
	}
	for _, tt := range tests {
		got := IsPalindrome(tt.input)
		if got != tt.want {
			t.Errorf("IsPalindrome(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestWordCount(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"hello world", 2},
		{"", 0},
		{"one", 1},
		{"  spaces   everywhere  ", 2},
	}
	for _, tt := range tests {
		got := WordCount(tt.input)
		if got != tt.want {
			t.Errorf("WordCount(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input  string
		maxLen int
		want   string
	}{
		{"short", 10, "short"},
		{"hello world", 5, "he..."},
		{"", 5, ""},
		{"abc", 3, "abc"},
		{"abcd", 3, "abc"},
	}
	for _, tt := range tests {
		got := Truncate(tt.input, tt.maxLen)
		if got != tt.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
		}
	}
}

func TestWordFrequency(t *testing.T) {
	freq := WordFrequency("the quick brown fox jumps over the lazy dog")
	if freq["the"] != 2 {
		t.Errorf("freq[the] = %d, want 2", freq["the"])
	}
	if freq["fox"] != 1 {
		t.Errorf("freq[fox] = %d, want 1", freq["fox"])
	}
}

func TestWordFrequencyConcurrent(t *testing.T) {
	inputs := []string{
		"hello world hello",
		"foo bar baz foo",
		"one two three one two",
	}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		for _, input := range inputs {
			wg.Add(1)
			go func(s string) {
				defer wg.Done()
				freq := WordFrequency(s)
				// Just verify it returns something
				if len(freq) == 0 {
					t.Errorf("expected non-empty frequency map for %q", s)
				}
			}(input)
		}
	}
	wg.Wait()
}

func TestWordFrequencyConcurrentWrite(t *testing.T) {
	var wg sync.WaitGroup
	numGoroutines := 50

	// Launch 50 goroutines with different inputs
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			// Each goroutine computes frequency for a unique input
			// Create strings with repeated "word" separated by spaces
			words := make([]string, index+1)
			for j := 0; j < len(words); j++ {
				words[j] = "word"
			}
			input := strings.Join(words, " ")
			freq := WordFrequency(input)

			// Verify the result is correct
			expectedCount := index + 1
			if freq["word"] != expectedCount {
				t.Errorf("WordFrequency iteration %d: freq[word] = %d, want %d", index, freq["word"], expectedCount)
			}
		}(i)
	}
	wg.Wait()
}

func TestCamelToSnake(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"CamelCase", "camel_case"},
		{"myVariable", "my_variable"},
		{"ID", "i_d"},
		{"simple", "simple"},
		{"", ""},
		{"HTMLParser", "h_t_m_l_parser"},
	}
	for _, tt := range tests {
		got := CamelToSnake(tt.input)
		if got != tt.want {
			t.Errorf("CamelToSnake(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestSnakeToCamel(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		// Basic conversions
		{"hello_world", "HelloWorld"},
		{"my_var_name", "MyVarName"},
		{"snake_case_string", "SnakeCaseString"},

		// Edge cases
		{"", ""},                  // Empty string
		{"already", "Already"},    // Single word (no underscores)
		{"a", "A"},                // Single character
		{"a_b", "AB"},             // Single character parts
		{"a_b_c", "ABC"},          // Multiple single character parts

		// Multiple underscores
		{"hello__world", "HelloWorld"},  // Double underscore
		{"_hello", "Hello"},             // Leading underscore
		{"hello_", "Hello"},             // Trailing underscore
		{"_hello_world_", "HelloWorld"}, // Leading and trailing underscores

		// Mixed case input (should still work)
		{"Hello_World", "HelloWorld"},
		{"HELLO_WORLD", "HelloWorld"},

		// Single underscore
		{"_", ""},

		// Numbers
		{"hello_123", "Hello123"},
		{"var_1_test", "Var1Test"},
	}
	for _, tt := range tests {
		got := SnakeToCamel(tt.input)
		if got != tt.want {
			t.Errorf("SnakeToCamel(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
