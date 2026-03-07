package strutil

import (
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
		{"hello_world", "HelloWorld"},
		{"snake_case_string", "SnakeCaseString"},
		{"simple", "Simple"},
		{"", ""},
		{"a", "A"},
		{"one_two_three", "OneTwoThree"},
		{"_leading_underscore", "LeadingUnderscore"},
		{"trailing_underscore_", "TrailingUnderscore"},
		{"__double_underscore__", "DoubleUnderscore"},
		{"mixed_CASE_input", "MixedCASEInput"},
		{"hello_world_test", "HelloWorldTest"},
		{"_", ""},
		{"__", ""},
	}
	for _, tt := range tests {
		got := SnakeToCamel(tt.input)
		if got != tt.want {
			t.Errorf("SnakeToCamel(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
