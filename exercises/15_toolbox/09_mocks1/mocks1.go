package mocks1

import (
	"errors"
	"fmt"
)

type Mailer interface {
	Send(to, text string) error
}

var ErrNoAddress = errors.New("no address")

type Service struct{ mail Mailer }

// Signup sends "Welcome, <name>!". Without an address it returns ErrNoAddress
// and sends nothing.
func (s Service) Signup(name, email string) error {
	if email == "" {
		return ErrNoAddress
	}
	if err := s.mail.Send(email, "Welcome, "+name+"!"); err != nil {
		return fmt.Errorf("welcome mail: %w", err)
	}
	return nil
}
