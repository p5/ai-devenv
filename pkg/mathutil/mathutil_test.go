package mathutil

import (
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

func TestLCM(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		// Basic cases
		{4, 6, 12},
		{3, 5, 15},
		{12, 18, 36},
		{10, 15, 30},
		{7, 11, 77},

		// Same numbers
		{5, 5, 5},
		{1, 1, 1},

		// One is multiple of the other
		{3, 9, 9},
		{4, 12, 12},
		{2, 8, 8},

		// Coprime numbers (GCD = 1)
		{2, 3, 6},
		{7, 13, 91},
		{1, 100, 100},

		// Edge cases with zero
		{0, 5, 0},
		{5, 0, 0},
		{0, 0, 0},

		// Negative numbers
		{-4, 6, 12},
		{4, -6, 12},
		{-4, -6, 12},
		{-3, -5, 15},

		// With 1
		{1, 5, 5},
		{1, 1, 1},

		// Larger numbers
		{21, 28, 84},
		{100, 150, 300},
	}
	for _, tt := range tests {
		got := LCM(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("LCM(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestLCMCommutative(t *testing.T) {
	// Test that LCM(a, b) == LCM(b, a)
	tests := []struct {
		a, b int
	}{
		{4, 6},
		{12, 18},
		{7, 11},
		{-4, 6},
		{0, 5},
	}
	for _, tt := range tests {
		got1 := LCM(tt.a, tt.b)
		got2 := LCM(tt.b, tt.a)
		if got1 != got2 {
			t.Errorf("LCM(%d, %d) = %d but LCM(%d, %d) = %d, want them equal", tt.a, tt.b, got1, tt.b, tt.a, got2)
		}
	}
}
