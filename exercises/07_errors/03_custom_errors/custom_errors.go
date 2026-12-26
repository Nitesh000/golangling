// custom_errors: Errors that carry data
//
// When callers need details, use your own error type. errors.As digs it out
// again, and errors.Join bundles several errors into one.
//
// YOUR TASK: complete the code. Someone filling in a form wants to see ALL
// problems at once, not one at a time.
//
// Check it:  go run . check custom_errors
// Stuck?     go run . hint custom_errors

package customerrors

// FieldError says which form field is wrong. Its text is "email: missing @".
type FieldError struct {
	Field   string
	Problem string
}

// TODO: make *FieldError an error.

type Form struct {
	Name, Email string
}

// Validate checks the form. An empty name is a FieldError{"name", "required"},
// an email without @ is a FieldError{"email", "missing @"}. Report both if
// both are wrong, and nil if all is well.
func Validate(f Form) error {
	// TODO
	return nil
}

// BadField returns the name of the first field that err complains about, or ""
// if there is no FieldError inside err.
func BadField(err error) string {
	// TODO
	return ""
}
