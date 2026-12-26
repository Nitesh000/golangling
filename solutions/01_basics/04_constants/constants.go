// constants: Things that never change (one possible solution)

package constants

// Weekday is a day of the week, starting with Monday = 1.
type Weekday int

// SecondsPerHour is computed by the compiler, not when the program runs.
const SecondsPerHour = 60 * 60

const (
	Monday Weekday = iota + 1
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)
