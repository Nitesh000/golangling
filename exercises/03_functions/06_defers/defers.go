// defers: Clean up later
//
// defer postpones a call until the function returns. Write the cleanup right
// next to the thing it cleans up, and it can't be forgotten:
//
//	f, _ := os.Open("data.txt")
//	defer f.Close()
//
// YOUR TASK: someone wrote the cleanup too early. Use defer so the program
// prints
//
//	lights on
//	oven on
//	baking bread
//	oven off
//	lights off
//	bakery closed
//
// Don't move any line; just add a word where it is needed.
//
// Check it:  go run . check defers
// Stuck?     go run . hint defers

package main

import "fmt"

func bake() {
	fmt.Println("lights on")
	fmt.Println("lights off")

	fmt.Println("oven on")
	fmt.Println("oven off")

	fmt.Println("baking bread")
}

func main() {
	bake()
	fmt.Println("bakery closed")
}
