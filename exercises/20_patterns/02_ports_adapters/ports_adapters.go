// ports_adapters: Hexagonal: ports & adapters
//
// Business rules should not know whether data lives in Postgres or in a map.
// So the rules define interfaces ("ports"), and the outside world plugs in
// implementations ("adapters"). Tests simply plug in fakes.
//
// YOUR TASK: define the two ports, write the service, and write MemoryRepo, an
// adapter that keeps users in memory.
//
// Register(ctx, email)
//  1. trims the address and makes it lowercase; without @ it's ErrInvalidEmail
//  2. returns ErrTaken when it is registered already
//  3. saves the user, then sends a mail with the subject "Welcome!"
//  4. if only the mail fails, returns the user together with an error that
//     wraps ErrWelcomeMail
//
// Check it:  go run . check ports_adapters
// Stuck?     go run . hint ports_adapters

package ports

import (
	"context"
	"errors"
)

var (
	ErrInvalidEmail = errors.New("invalid email")
	ErrTaken        = errors.New("email already registered")
	ErrNotFound     = errors.New("user not found")
	ErrWelcomeMail  = errors.New("welcome mail failed")
)

type User struct{ Email string }

// Repo stores users. ByEmail returns ErrNotFound for unknown addresses.
type Repo interface {
	// TODO: ByEmail(ctx, email) and Save(ctx, user)
}

// Mailer sends mails.
type Mailer interface {
	// TODO: Send(ctx, to, subject)
}

type Service struct {
	// TODO
}

func NewService(r Repo, m Mailer) *Service { return &Service{} }

func (s *Service) Register(ctx context.Context, email string) (User, error) {
	// TODO
	return User{}, nil
}

// MemoryRepo is a Repo for tests and small tools.
type MemoryRepo struct {
	// TODO
}

func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{} }
