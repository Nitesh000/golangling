// printing: A receipt with Printf (one possible solution)

package main

import "fmt"

func main() {
	coffee, cake := 3.5, 4.25
	name := "Ada"

	fmt.Printf("%-10s x%d %6.2f\n", "Coffee", 2, coffee*2)
	fmt.Printf("%-10s x%d %6.2f\n", "Cake", 1, cake)
	fmt.Printf("Total: %.2f\n", coffee*2+cake)
	fmt.Printf("Customer %q is a %T\n", name, name)
}
