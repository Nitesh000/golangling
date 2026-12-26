package modulesquiz

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// The answers are hashed so that reading this file doesn't spoil the quiz.
func TestAnswers(t *testing.T) {
	want := []string{"5788", "ecc2", "f2cd", "61b8", "e6b1"}
	for i, a := range []string{Answer1, Answer2, Answer3, Answer4, Answer5} {
		t.Run(fmt.Sprintf("question %d", i+1), func(t *testing.T) {
			sum := sha256.Sum256(fmt.Appendf(nil, "%d%s", i+1, strings.ToLower(strings.TrimSpace(a))))
			if got := fmt.Sprintf("%x", sum[:2]); got != want[i] {
				t.Errorf("%q is not it", a)
			}
		})
	}
}
