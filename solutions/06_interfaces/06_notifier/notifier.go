// notifier: Checkpoint: swap the parts (one possible solution)

package notifier

import "errors"

// EmailSender stands for the real thing. Don't change it.
type EmailSender struct{}

func (EmailSender) Send(to, msg string) error {
	return errors.New("no mail server here! (is the test really using its own Sender?)")
}

type Sender interface {
	Send(to, msg string) error
}

type Welcomer struct {
	sender Sender
}

func NewWelcomer(s Sender) *Welcomer {
	return &Welcomer{sender: s}
}

func (w *Welcomer) Welcome(name string) error {
	return w.sender.Send(name, "Welcome, "+name+"!")
}

// Multi is itself a Sender, so it fits anywhere a single one does.
type Multi []Sender

func (m Multi) Send(to, msg string) error {
	var first error
	for _, s := range m {
		if err := s.Send(to, msg); err != nil && first == nil {
			first = err
		}
	}
	return first
}
