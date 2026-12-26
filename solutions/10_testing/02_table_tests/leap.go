package tabletests

// IsLeap reports whether year has 366 days: every 4th year does, except full
// centuries, except every 4th century.
func IsLeap(year int) bool {
	return year%4 == 0 && year%100 != 0 || year%400 == 0
}
