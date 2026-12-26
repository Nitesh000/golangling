package validators

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func valid() SignUp {
	return SignUp{Name: "Ada", Email: "ada@example.com", Age: 36, Plan: "pro"}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name   string
		change func(*SignUp)
		want   map[string]string
	}{
		{"all fine", func(*SignUp) {}, map[string]string{}},
		{"no name", func(s *SignUp) { s.Name = "" }, map[string]string{"Name": "required"}},
		{"short name", func(s *SignUp) { s.Name = "Al" }, map[string]string{"Name": "min"}},
		{"long name", func(s *SignUp) { s.Name = "abcdefghijklmnopqrstu" }, map[string]string{"Name": "max"}},
		{"two problems", func(s *SignUp) { s.Email = "nope"; s.Age = 17 }, map[string]string{"Email": "email", "Age": "gte"}},
		{"too old", func(s *SignUp) { s.Age = 131 }, map[string]string{"Age": "lte"}},
		{"unknown plan", func(s *SignUp) { s.Plan = "gold" }, map[string]string{"Plan": "oneof"}},
		{"bad site", func(s *SignUp) { s.Site = "my site" }, map[string]string{"Site": "url"}},
		{"good site", func(s *SignUp) { s.Site = "https://go.dev" }, map[string]string{}},
		{"too many tags", func(s *SignUp) { s.Tags = []string{"a", "b", "c", "d"} }, map[string]string{"Tags": "max"}},
		{"empty tag", func(s *SignUp) { s.Tags = []string{"a", ""} }, map[string]string{"Tags[1]": "required"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := valid()
			tt.change(&s)
			assert.Equal(t, tt.want, Check(s))
		})
	}
}
