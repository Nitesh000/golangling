// switches: Traffic lights
//
// A switch is a tidy way to write a chain of ifs. Only the matching case runs,
// so there is no break. One case may list several values, and a switch
// without a value picks the first case that is true.
//
// YOUR TASK: write both functions with a switch.
//
// Check it:  go run . check switches
// Stuck?     go run . hint switches

package switches

// Action says what to do at a traffic light:
// "red" -> "stop", "yellow" -> "slow down", "green" and "blinking green" ->
// "go", anything else -> "be careful".
func Action(light string) string {
	// TODO
	return ""
}

// Season returns the northern-hemisphere season of a month (1-12):
// 12, 1, 2 "winter"; 3-5 "spring"; 6-8 "summer"; 9-11 "autumn".
// Any other number gives "unknown".
func Season(month int) string {
	// TODO
	return ""
}
