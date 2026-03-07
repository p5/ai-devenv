package mathutil

import (
	"fmt"
	"math"
	"testing"
)

func TestClamp(t *testing.T) {
	tests := []struct {
		v, min, max, want float64
	}{
		{5, 0, 10, 5},
		{-1, 0, 10, 0},
		{15, 0, 10, 10},
		{0, 0, 10, 0},
		{10, 0, 10, 10},
	}
	for _, tt := range tests {
		got := Clamp(tt.v, tt.min, tt.max)
		if got != tt.want {
			t.Errorf("Clamp(%v, %v, %v) = %v, want %v", tt.v, tt.min, tt.max, got, tt.want)
		}
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		input, want int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
	}
	for _, tt := range tests {
		got := Abs(tt.input)
		if got != tt.want {
			t.Errorf("Abs(%d) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestMaxMin(t *testing.T) {
	if Max(3, 5) != 5 {
		t.Error("Max(3,5) should be 5")
	}
	if Max(5, 3) != 5 {
		t.Error("Max(5,3) should be 5")
	}
	if Min(3, 5) != 3 {
		t.Error("Min(3,5) should be 3")
	}
	if Min(5, 3) != 3 {
		t.Error("Min(5,3) should be 3")
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		input []int
		want  int
	}{
		{[]int{1, 2, 3}, 6},
		{[]int{}, 0},
		{[]int{-1, 1}, 0},
		{[]int{42}, 42},
	}
	for _, tt := range tests {
		got := Sum(tt.input...)
		if got != tt.want {
			t.Errorf("Sum(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestMean(t *testing.T) {
	tests := []struct {
		input []float64
		want  float64
	}{
		{[]float64{1, 2, 3}, 2.0},
		{[]float64{}, 0},
		{[]float64{10}, 10.0},
	}
	for _, tt := range tests {
		got := Mean(tt.input)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("Mean(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestIsPrime(t *testing.T) {
	primes := []int{2, 3, 5, 7, 11, 13, 97}
	for _, n := range primes {
		if !IsPrime(n) {
			t.Errorf("IsPrime(%d) = false, want true", n)
		}
	}

	notPrimes := []int{0, 1, 4, 6, 9, 15, 100}
	for _, n := range notPrimes {
		if IsPrime(n) {
			t.Errorf("IsPrime(%d) = true, want false", n)
		}
	}
}

func TestFibonacci(t *testing.T) {
	tests := []struct {
		n, want int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{5, 5},
		{10, 55},
	}
	for _, tt := range tests {
		got := Fibonacci(tt.n)
		if got != tt.want {
			t.Errorf("Fibonacci(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestRoundTo(t *testing.T) {
	tests := []struct {
		v      float64
		places int
		want   float64
	}{
		{3.14159, 2, 3.14},
		{3.14159, 0, 3.0},
		{2.5, 0, 3.0},
	}
	for _, tt := range tests {
		got := RoundTo(tt.v, tt.places)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("RoundTo(%v, %d) = %v, want %v", tt.v, tt.places, got, tt.want)
		}
	}
}

func TestFactorial(t *testing.T) {
	tests := []struct {
		n    int64
		want int64
	}{
		{0, 1},      // base case: 0! = 1
		{1, 1},      // 1! = 1
		{2, 2},      // 2! = 2
		{3, 6},      // 3! = 6
		{4, 24},     // 4! = 24
		{5, 120},    // 5! = 120
		{10, 3628800},   // 10! = 3,628,800
		{20, 2432902008176640000}, // 20! = 2,432,902,008,176,640,000
		{-1, 1},     // negative: should return 1
		{-5, 1},     // negative: should return 1
	}
	for _, tt := range tests {
		got := Factorial(tt.n)
		if got != tt.want {
			t.Errorf("Factorial(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestFactorialOverflow(t *testing.T) {
	// Test that Factorial panics for n > 20 to prevent overflow
	tests := []int64{21, 25, 50, 100, 1000}
	for _, n := range tests {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("Factorial(%d) should panic but didn't", n)
				}
			}()
			Factorial(n)
		})
	}
}
