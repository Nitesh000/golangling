// mocks1: testify/mock: did you really call? (one possible solution)

package mocks1

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockMailer struct{ mock.Mock }

func (m *mockMailer) Send(to, text string) error {
	return m.Called(to, text).Error(0)
}

func TestSignup(t *testing.T) {
	m := &mockMailer{}
	m.On("Send", "ada@example.com", "Welcome, Ada!").Return(nil).Once()
	assert.NoError(t, Service{m}.Signup("Ada", "ada@example.com"))
	m.AssertExpectations(t)
}

func TestMailerFails(t *testing.T) {
	down := errors.New("server down")
	m := &mockMailer{}
	m.On("Send", mock.Anything, mock.Anything).Return(down)
	assert.ErrorIs(t, Service{m}.Signup("Ada", "ada@example.com"), down)
}

func TestNoAddress(t *testing.T) {
	m := &mockMailer{}
	m.On("Send", mock.Anything, mock.Anything).Return(nil).Maybe()
	assert.ErrorIs(t, Service{m}.Signup("Ada", ""), ErrNoAddress)
	m.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
}
