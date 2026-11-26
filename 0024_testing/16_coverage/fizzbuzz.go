package coverage

import "fmt"

func fizzbuzz(x int) string {
	switch [2]bool{x%3 == 0, x%5 == 0} {
	case [2]bool{true, true}:
		return "FizzBuzz"
	case [2]bool{true, false}:
		return "Fizz"
	case [2]bool{false, true}:
		return "Buzz"
	default:
		return fmt.Sprint(x)
	}
}
