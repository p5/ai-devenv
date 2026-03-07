// Command demo shows a quick demo of the utility packages.
package main

import (
	"fmt"

	"github.com/p5/ai-devenv/pkg/mathutil"
	"github.com/p5/ai-devenv/pkg/strutil"
)

func main() {
	fmt.Println("=== strutil ===")
	fmt.Printf("Reverse(\"hello\") = %q\n", strutil.Reverse("hello"))
	fmt.Printf("IsPalindrome(\"racecar\") = %v\n", strutil.IsPalindrome("racecar"))
	fmt.Printf("WordCount(\"hello world\") = %d\n", strutil.WordCount("hello world"))
	fmt.Printf("CamelToSnake(\"MyVariable\") = %q\n", strutil.CamelToSnake("MyVariable"))

	fmt.Println("\n=== mathutil ===")
	fmt.Printf("IsPrime(97) = %v\n", mathutil.IsPrime(97))
	fmt.Printf("Fibonacci(10) = %d\n", mathutil.Fibonacci(10))
	fmt.Printf("Clamp(15, 0, 10) = %v\n", mathutil.Clamp(15, 0, 10))
	fmt.Printf("Sum(1,2,3,4,5) = %d\n", mathutil.Sum(1, 2, 3, 4, 5))
}
