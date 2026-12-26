// json1: Talking JSON (one possible solution)

package json1

import (
	"encoding/json"
	"strings"
)

type User struct {
	ID       int      `json:"id"`
	Name     string   `json:"full_name"`
	Email    string   `json:"email,omitempty"`
	Password string   `json:"-"`
	Tags     []string `json:"tags"`
}

func Encode(u User) (string, error) {
	data, err := json.Marshal(u)
	return string(data), err
}

// Decode parses a user and returns an error for fields that User doesn't have.
// That way a typo like "emial" doesn't go unnoticed.
func Decode(s string) (User, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	var u User
	if err := dec.Decode(&u); err != nil {
		return User{}, err
	}
	return u, nil
}
