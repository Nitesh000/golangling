// printing: A receipt with Printf
//
// fmt.Printf fills placeholders ("verbs") in a template:
//
//	fmt.Printf("%s has %d points\n", "Ada", 42)
//
// YOUR TASK: fill in the four templates to print this receipt. The dots show
// the spaces; names take 10 characters and prices 6.
//
//	Coffee·····x2···7.00
//	Cake·······x1···4.25
//	Total: 11.25
//	Customer "Ada" is a string
//
// Check it:  go run . check printing
// Stuck?     go run . hint printing

package main

import "fmt"

func main() {
	coffee, cake := 3.5, 4.25
	name := "Ada"

	fmt.Printf("TODO\n", "Coffee", 2, coffee*2)
	fmt.Printf("TODO\n", "Cake", 1, cake)
	fmt.Printf("Total: TODO\n", coffee*2+cake)
	fmt.Printf("Customer TODO is a TODO\n", name, name)
}
