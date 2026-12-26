// mocks1: testify/mock: did you really call?
//
// A fake is a small working replacement. A mock records its calls and complains
// about unexpected ones. Use mocks when the call itself is what matters, like a
// mail that must go out.
//
// The mock is ready. YOUR TASK: test Service.Signup in mocks1.go well enough to
// catch all planted bugs.
//
// Check it:  go run . check mocks1
// Stuck?     go run . hint mocks1

package mocks1

import (
	"testing"

	"github.com/stretchr/testify/mock"
)

type mockMailer struct{ mock.Mock }

func (m *mockMailer) Send(to, text string) error {
	return m.Called(to, text).Error(0)
}

func TestSignup(t *testing.T) {
	m := &mockMailer{}
	m.On("Send", mock.Anything, mock.Anything).Return(nil)
	// TODO: this accepts every mail. Be strict, and test the problems too.
	Service{m}.Signup("Ada", "ada@example.com")
}
