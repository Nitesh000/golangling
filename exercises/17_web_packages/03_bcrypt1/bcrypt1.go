// bcrypt1: bcrypt: never store passwords
//
// This login "works", and the next data leak will reveal every password: equal
// passwords have equal hashes, and SHA-256 can be brute-forced at lightning
// speed.
//
// YOUR TASK: switch to bcrypt. Return ErrLogin for a wrong password AND for an
// unknown user, so that nobody learns which users exist.
//
// Check it:  go run . check bcrypt1
// Stuck?     go run . hint bcrypt1

package bcrypt1

import (
	"crypto/sha256"
	"errors"
	"fmt"
)

var ErrLogin = errors.New("wrong user name or password")

type Users struct {
	hashes map[string]string
}

func NewUsers() *Users { return &Users{hashes: map[string]string{}} }

func hash(password string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(password)))
}

func (u *Users) Register(name, password string) error {
	u.hashes[name] = hash(password)
	return nil
}

func (u *Users) Login(name, password string) error {
	h, ok := u.hashes[name]
	if !ok {
		return errors.New("no such user")
	}
	if h != hash(password) {
		return ErrLogin
	}
	return nil
}
