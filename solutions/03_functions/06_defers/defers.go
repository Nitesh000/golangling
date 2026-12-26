// defers: Clean up later (one possible solution)

package main

import "fmt"

func bake() {
	fmt.Println("lights on")
	defer fmt.Println("lights off")

	fmt.Println("oven on")
	defer fmt.Println("oven off")

	fmt.Println("baking bread")
}

func main() {
	bake()
	fmt.Println("bakery closed")
}
