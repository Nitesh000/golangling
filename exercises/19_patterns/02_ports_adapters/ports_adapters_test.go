package ports

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type outbox struct {
	sent []string
	err  error
}

func (o *outbox) Send(_ context.Context, to, subject string) error {
	if o.err != nil {
		return o.err
	}
	o.sent = append(o.sent, to+"|"+subject)
	return nil
}

type brokenRepo struct{ err error }

func (b brokenRepo) ByEmail(context.Context, string) (User, error) { return User{}, b.err }
func (b brokenRepo) Save(context.Context, User) error              { return b.err }

func TestRegister(t *testing.T) {
	repo, mail := NewMemoryRepo(), &outbox{}
	s := NewService(repo, mail)
	u, err := s.Register(t.Context(), "  Ada@Example.com ")
	require.NoError(t, err)
	assert.Equal(t, User{"ada@example.com"}, u)
	assert.Equal(t, []string{"ada@example.com|Welcome!"}, mail.sent)
	stored, err := repo.ByEmail(t.Context(), "ada@example.com")
	require.NoError(t, err)
	assert.Equal(t, u, stored)

	_, err = s.Register(t.Context(), "ADA@example.com")
	assert.ErrorIs(t, err, ErrTaken)
	_, err = s.Register(t.Context(), "nope")
	assert.ErrorIs(t, err, ErrInvalidEmail)
	assert.Len(t, mail.sent, 1, "only successful registrations get a mail")
}

func TestFailures(t *testing.T) {
	down := errors.New("connection refused")
	mail := &outbox{}
	_, err := NewService(brokenRepo{down}, mail).Register(t.Context(), "a@b.c")
	assert.ErrorIs(t, err, down)
	assert.NotErrorIs(t, err, ErrTaken, "a broken database doesn't mean the address is taken")
	assert.Empty(t, mail.sent)

	repo := NewMemoryRepo()
	u, err := NewService(repo, &outbox{err: down}).Register(t.Context(), "a@b.c")
	assert.ErrorIs(t, err, ErrWelcomeMail)
	assert.Equal(t, "a@b.c", u.Email, "the user is registered although the mail failed")
	_, err = repo.ByEmail(t.Context(), "a@b.c")
	assert.NoError(t, err)
}
