// jwt1: JWT: signed, not secret (one possible solution)

package jwt1

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Auth struct {
	Secret []byte
	Now    func() time.Time // time.Now in real life
}

type User struct{ Name, Role string }

type claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func (a *Auth) Issue(u User, ttl time.Duration) (string, error) {
	now := a.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.Name,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}).SignedString(a.Secret)
}

func (a *Auth) Verify(token string) (User, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c,
		func(*jwt.Token) (any, error) { return a.Secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(a.Now),
	)
	if err != nil {
		return User{}, err
	}
	return User{Name: c.Subject, Role: c.Role}, nil
}
