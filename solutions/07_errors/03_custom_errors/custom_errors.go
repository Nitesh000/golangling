// custom_errors: Errors that carry data (one possible solution)

package customerrors

import (
	"errors"
	"fmt"
	"strings"
)

// FieldError says which form field is wrong. Its text is "email: missing @".
type FieldError struct {
	Field   string
	Problem string
}

func (e *FieldError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Problem) }

type Form struct {
	Name, Email string
}

// Validate checks the form. An empty name is a FieldError{"name", "required"},
// an email without @ is a FieldError{"email", "missing @"}. Report both if
// both are wrong, and nil if all is well.
func Validate(f Form) error {
	var errs []error
	if f.Name == "" {
		errs = append(errs, &FieldError{"name", "required"})
	}
	if !strings.Contains(f.Email, "@") {
		errs = append(errs, &FieldError{"email", "missing @"})
	}
	return errors.Join(errs...)
}

// BadField returns the name of the first field that err complains about, or ""
// if there is no FieldError inside err.
func BadField(err error) string {
	var fe *FieldError
	if errors.As(err, &fe) {
		return fe.Field
	}
	return ""
}
