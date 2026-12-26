// if_else: Too hot, too cold (one possible solution)

package ifelse

// Describe judges a temperature in degrees Celsius.
func Describe(celsius int) string {
	if celsius < 18 {
		return "too cold"
	}
	if celsius > 26 {
		return "too hot"
	}
	return "just right"
}
