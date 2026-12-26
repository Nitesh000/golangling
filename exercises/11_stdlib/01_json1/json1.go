// json1: Talking JSON
//
// encoding/json maps structs to JSON. Only exported fields take part, and tags
// control the names:
//
//	type Point struct {
//		X int `json:"x"`
//	}
//	data, err := json.Marshal(p)
//	err = json.Unmarshal(data, &p)
//
// YOUR TASK: add tags so that a User looks like this, without an "email" when
// it is empty, and NEVER with the password:
//
//	{"id":1,"full_name":"Ada","email":"ada@example.com","tags":["admin"]}
//
// Then write the two functions.
//
// Check it:  go run . check json1
// Stuck?     go run . hint json1

package json1

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
	Tags     []string
}

func Encode(u User) (string, error) {
	// TODO
	return "", nil
}

// Decode parses a user and returns an error for fields that User doesn't have.
// That way a typo like "emial" doesn't go unnoticed.
func Decode(s string) (User, error) {
	// TODO
	return User{}, nil
}
