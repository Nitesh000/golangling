// bcrypt1: bcrypt: never store passwords (one possible solution)

package bcrypt1

import (
	"errors"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

var ErrLogin = errors.New("wrong user name or password")

type Users struct {
	hashes map[string]string
}

func NewUsers() *Users { return &Users{hashes: map[string]string{}} }

func (u *Users) Register(name, password string) error {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.hashes[name] = string(h)
	return nil
}

// dummy is compared against when the user doesn't exist, so that both cases
// take the same time.
var dummy = sync.OnceValue(func() []byte {
	h, _ := bcrypt.GenerateFromPassword([]byte("dummy"), bcrypt.DefaultCost)
	return h
})

func (u *Users) Login(name, password string) error {
	h, ok := u.hashes[name]
	if !ok {
		bcrypt.CompareHashAndPassword(dummy(), []byte(password))
		return ErrLogin
	}
	if bcrypt.CompareHashAndPassword([]byte(h), []byte(password)) != nil {
		return ErrLogin
	}
	return nil
}
