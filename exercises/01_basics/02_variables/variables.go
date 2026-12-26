// variables: Boxes with names
//
// Variables are boxes with a name and a type. The type never changes.
//
//	var name string = "Ada"
//	var year int            // no value given: starts at 0
//
// YOUR TASK: declare the five missing variables (name, age, height, lovesGo,
// bugs) so the program prints
//
//	Gopher is 16 years old
//	Height: 0.35 m
//	Loves Go: true
//	Bugs so far: 0
//
// Check it:  go run . check variables
// Stuck?     go run . hint variables

package main

import "fmt"

func main() {
	// TODO: declare the variables here.

	fmt.Println(name, "is", age, "years old")
	fmt.Println("Height:", height, "m")
	fmt.Println("Loves Go:", lovesGo)
	fmt.Println("Bugs so far:", bugs)
}
