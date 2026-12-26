package customerrors

import (
	"errors"
	"fmt"
	"testing"
)

func TestFieldError(t *testing.T) {
	var err any = &FieldError{"email", "missing @"}
	e, ok := err.(error)
	if !ok {
		t.Fatal("*FieldError is not an error yet: which method is missing?")
	}
	if e.Error() != "email: missing @" {
		t.Errorf("text = %q, want %q", e, "email: missing @")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		form Form
		want string
	}{
		{Form{"Ada", "ada@example.com"}, ""},
		{Form{"", "ada@example.com"}, "name: required"},
		{Form{"Ada", "nope"}, "email: missing @"},
		{Form{"", ""}, "name: required\nemail: missing @"},
	}
	for _, tt := range tests {
		got := ""
		if err := Validate(tt.form); err != nil {
			got = err.Error()
		}
		if got != tt.want {
			t.Errorf("Validate(%+v)\n got %q\nwant %q", tt.form, got, tt.want)
		}
	}
}

func TestBadField(t *testing.T) {
	err := fmt.Errorf("sign up failed: %w", Validate(Form{"Ada", "nope"}))
	if got := BadField(err); got != "email" {
		t.Errorf("BadField = %q, want %q (the FieldError is wrapped)", got, "email")
	}
	if got := BadField(errors.New("other")); got != "" {
		t.Errorf("BadField of another error = %q, want empty", got)
	}
}
