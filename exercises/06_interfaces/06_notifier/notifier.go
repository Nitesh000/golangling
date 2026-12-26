// notifier: Checkpoint: swap the parts
//
// Checkpoint! Welcomer is glued to EmailSender, so testing it would send real
// e-mails and nobody can switch to SMS.
//
// YOUR TASK:
//  1. Define an interface Sender with the method Send(to, msg string) error.
//  2. Make Welcomer work with any Sender, passed to NewWelcomer.
//  3. Write Multi, a Sender that passes messages on to several others. It
//     tries all of them and returns the first error, if any.
//
// Check it:  go run . check notifier
// Stuck?     go run . hint notifier

package notifier

import "errors"

// EmailSender stands for the real thing. Don't change it.
type EmailSender struct{}

func (EmailSender) Send(to, msg string) error {
	return errors.New("no mail server here! (is the test really using its own Sender?)")
}

// TODO: type Sender interface

type Welcomer struct {
	email EmailSender
}

func NewWelcomer() *Welcomer {
	return &Welcomer{}
}

func (w *Welcomer) Welcome(name string) error {
	return w.email.Send(name, "Welcome, "+name+"!")
}

// TODO: type Multi []Sender, with a Send method
