// ports_adapters: Hexagonal: ports & adapters (one possible solution)

package ports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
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
	ByEmail(ctx context.Context, email string) (User, error)
	Save(ctx context.Context, u User) error
}

// Mailer sends mails.
type Mailer interface {
	Send(ctx context.Context, to, subject string) error
}

type Service struct {
	repo Repo
	mail Mailer
}

func NewService(r Repo, m Mailer) *Service { return &Service{repo: r, mail: m} }

func (s *Service) Register(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return User{}, ErrInvalidEmail
	}
	switch _, err := s.repo.ByEmail(ctx, email); {
	case err == nil:
		return User{}, ErrTaken
	case !errors.Is(err, ErrNotFound):
		return User{}, fmt.Errorf("look up user: %w", err)
	}
	u := User{Email: email}
	if err := s.repo.Save(ctx, u); err != nil {
		return User{}, fmt.Errorf("save user: %w", err)
	}
	if err := s.mail.Send(ctx, email, "Welcome!"); err != nil {
		return u, fmt.Errorf("%w: %w", ErrWelcomeMail, err)
	}
	return u, nil
}

// MemoryRepo is a Repo for tests and small tools.
type MemoryRepo struct {
	mu    sync.Mutex
	users map[string]User
}

func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{users: map[string]User{}} }

func (r *MemoryRepo) ByEmail(_ context.Context, email string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (r *MemoryRepo) Save(_ context.Context, u User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[u.Email] = u
	return nil
}
