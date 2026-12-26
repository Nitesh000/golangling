package bcrypt1

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestStorage(t *testing.T) {
	u := NewUsers()
	require.NoError(t, u.Register("ada", "gopher123"))
	require.NoError(t, u.Register("bob", "gopher123"))
	cost, err := bcrypt.Cost([]byte(u.hashes["ada"]))
	require.NoError(t, err, "the stored value is not a bcrypt hash")
	assert.GreaterOrEqual(t, cost, bcrypt.DefaultCost, "use at least the default cost")
	assert.NotEqual(t, u.hashes["ada"], u.hashes["bob"], "equal passwords must not have equal hashes")
	assert.Error(t, u.Register("eve", strings.Repeat("x", 100)), "bcrypt can't handle more than 72 bytes; report that")
}

func TestLogin(t *testing.T) {
	u := NewUsers()
	require.NoError(t, u.Register("ada", "gopher123"))
	assert.NoError(t, u.Login("ada", "gopher123"))
	assert.ErrorIs(t, u.Login("ada", "wrong"), ErrLogin)
	assert.ErrorIs(t, u.Login("nobody", "x"), ErrLogin, "don't reveal that the user is unknown")
}
