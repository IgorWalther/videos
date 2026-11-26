package add

import "fmt"

// The naming convention to declare examples for the package, a function F, a type T and method M on type T are:
//
// func Example() { ... }
// func ExampleF() { ... }
// func ExampleT() { ... }
// func ExampleT_M() { ... }

// Multiple example functions for a package/type/function/method may be provided by
// appending a distinct suffix to the name. The suffix must start with a lower-case letter.

// func Example_suffix() { ... }
// func ExampleF_suffix() { ... }
// func ExampleT_suffix() { ... }
// func ExampleT_M_suffix() { ... }

// The package also runs and verifies example code.
// Example functions may include a concluding line comment that begins with "Output:"
// and is compared with the standard output of the function when the tests are run.
// (The comparison ignores leading and trailing space.) These are examples of an example:

// The comment prefix "Unordered output:" is like "Output:", but matches any line order

func ExampleAdd() {
	fmt.Printf("%d", Add(1, 2))
	// Output: 3
}

func ExampleAdd_fail() {
	fmt.Printf("%d", Add(1, 2))
	// Output: 53
}

// Example functions without output comments are compiled but not executed.

func ExampleAdd_compiles() {
	fmt.Printf("%d", Add(1, 2))
	// put: 3
}
