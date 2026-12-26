// switches: Traffic lights (one possible solution)

package switches

// Action says what to do at a traffic light:
// "red" -> "stop", "yellow" -> "slow down", "green" and "blinking green" ->
// "go", anything else -> "be careful".
func Action(light string) string {
	switch light {
	case "red":
		return "stop"
	case "yellow":
		return "slow down"
	case "green", "blinking green":
		return "go"
	default:
		return "be careful"
	}
}

// Season returns the northern-hemisphere season of a month (1-12):
// 12, 1, 2 "winter"; 3-5 "spring"; 6-8 "summer"; 9-11 "autumn".
// Any other number gives "unknown".
func Season(month int) string {
	switch {
	case month < 1 || month > 12:
		return "unknown"
	case month <= 2 || month == 12:
		return "winter"
	case month <= 5:
		return "spring"
	case month <= 8:
		return "summer"
	default:
		return "autumn"
	}
}
