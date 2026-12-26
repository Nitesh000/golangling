// go_examples: Documentation that can't lie (one possible solution)

package goexamples

import "fmt"

func ExampleSlug() {
	fmt.Println(Slug("Hello, World!"))
	// Output: hello-world
}

func ExampleSlug_numbers() {
	fmt.Println(Slug("Top 10 tunnels"))
	// Output: top-10-tunnels
}
