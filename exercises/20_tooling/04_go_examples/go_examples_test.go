// go_examples: Documentation that can't lie
//
// The best documentation is an example. In Go an example is also a test: it
// appears on pkg.go.dev, and `go test` compares what it prints with the
// comment at its end:
//
//	func ExampleDouble() {
//		fmt.Println(Double(2))
//		// Output: 4
//	}
//
// YOUR TASK: write examples for Slug in go_examples.go that show what it does,
// and catch all planted bugs on the way.
//
// Check it:  go run . check go_examples
// Stuck?     go run . hint go_examples

package goexamples

import "fmt"

func ExampleSlug() {
	fmt.Println(Slug("Gophers"))
	// TODO: Without an Output comment this never runs.
}
