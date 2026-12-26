// constants: Things that never change
//
// Constants hold values that are known when the program is compiled and can
// never change. For a series of related constants, iota counts for you:
//
//	const (
//		Small = iota // 0
//		Medium       // 1
//		Large        // 2
//	)
//
// YOUR TASK:
//  1. Declare the constant SecondsPerHour (compute it: 60 * 60).
//  2. Declare Monday to Sunday with the type Weekday, using iota. Monday must
//     be 1 and Sunday 7.
//
// Check it:  go run . check constants
// Stuck?     go run . hint constants

package constants

// Weekday is a day of the week, starting with Monday = 1.
type Weekday int

// TODO: declare SecondsPerHour.

// TODO: declare Monday ... Sunday.
