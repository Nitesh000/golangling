// variables: Boxes with names (one possible solution)

package main

import "fmt"

func main() {
	var name string = "Gopher"
	var age int = 16
	var height float64 = 0.35
	var lovesGo bool = true
	var bugs int // the zero value of int is 0

	fmt.Println(name, "is", age, "years old")
	fmt.Println("Height:", height, "m")
	fmt.Println("Loves Go:", lovesGo)
	fmt.Println("Bugs so far:", bugs)
}
