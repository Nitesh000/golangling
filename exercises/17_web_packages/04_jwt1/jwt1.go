// jwt1: JWT: signed, not secret
//
// A JSON Web Token carries claims ("I am ada, an admin") and a signature.
// Everybody can read it, but only the server can create a valid one.
//
// YOUR TASK: write Issue and Verify. Verify must reject tokens that are
// changed, expired, without an expiry date, or signed with anything other
// than HS256.
//
// Check it:  go run . check jwt1
// Stuck?     go run . hint jwt1

package jwt1

import (
	"errors"
	"time"
)

type Auth struct {
	Secret []byte
	Now    func() time.Time // time.Now in real life
}

type User struct{ Name, Role string }

// TODO: a claims type

func (a *Auth) Issue(u User, ttl time.Duration) (string, error) {
	// TODO
	return "", errors.New("not written yet")
}

func (a *Auth) Verify(token string) (User, error) {
	// TODO
	return User{}, nil
}
