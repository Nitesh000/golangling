package notifier

import (
	"errors"
	"testing"
)

type fake struct {
	sent []string
	err  error
}

func (f *fake) Send(to, msg string) error {
	f.sent = append(f.sent, to+": "+msg)
	return f.err
}

func TestWelcome(t *testing.T) {
	f := &fake{}
	if err := NewWelcomer(f).Welcome("Ada"); err != nil {
		t.Fatal(err)
	}
	if len(f.sent) != 1 || f.sent[0] != "Ada: Welcome, Ada!" {
		t.Errorf("sent %q, want one message %q", f.sent, "Ada: Welcome, Ada!")
	}
}

func TestMulti(t *testing.T) {
	down := errors.New("sms is down")
	a, b, c := &fake{}, &fake{err: down}, &fake{}
	err := NewWelcomer(Multi{a, b, c}).Welcome("Bob")
	if !errors.Is(err, down) {
		t.Errorf("err = %v, want %v", err, down)
	}
	if len(a.sent) != 1 || len(b.sent) != 1 || len(c.sent) != 1 {
		t.Errorf("messages per sender: %d, %d, %d, want one each even when one fails", len(a.sent), len(b.sent), len(c.sent))
	}
	var _ Sender = EmailSender{}
}
