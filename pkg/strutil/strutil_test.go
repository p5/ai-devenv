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

func TestWordFrequencyConcurrentWrite(t *testing.T) {
	// Launch 50 goroutines with different inputs to test concurrent writes
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Create unique input for each goroutine
			input := "word" + string(rune('a'+id%26)) + " test" + string(rune('a'+(id+1)%26))
			freq := WordFrequency(input)
			if len(freq) == 0 {
				t.Errorf("goroutine %d: expected non-empty frequency map", id)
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
		{"hello_world", "HelloWorld"},
		{"my_var_name", "MyVarName"},
		{"", ""},
		{"already", "Already"},
		{"single", "Single"},
		{"a", "A"},
		{"_leading", "Leading"},
		{"trailing_", "Trailing"},
		{"multiple___underscores", "MultipleUnderscores"},
		{"_", ""},
		{"__", ""},
		{"snake_case_example", "SnakeCaseExample"},
		{"lowercase", "Lowercase"},
		{"UPPER", "UPPER"},
		{"mixed_CASE_string", "MixedCASEString"},
	}
	for _, tt := range tests {
		got := SnakeToCamel(tt.input)
		if got != tt.want {
			t.Errorf("SnakeToCamel(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
