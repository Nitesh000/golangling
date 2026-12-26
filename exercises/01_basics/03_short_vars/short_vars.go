// short_vars: The := shortcut
//
// Inside functions there is a shorter way to declare a variable. Go works out
// the type from the value:
//
//	count := 10      // new variable
//	count = 11       // new value for the same variable
//
// YOUR TASK: the program doesn't compile. Read the two errors and fix them,
// so it prints "score: 25".
//
// Check it:  go run . check short_vars
// Stuck?     go run . hint short_vars

package main

import "fmt"

func main() {
	level := 3
	score := 10
	score := score + 15
	fmt.Println("score:", score)
}
