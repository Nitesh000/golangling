package jwt1

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokens(t *testing.T) {
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	a := &Auth{Secret: []byte("a-secret-of-at-least-32-bytes-!!"), Now: func() time.Time { return now }}
	ada := User{"ada", "admin"}

	token, err := a.Issue(ada, time.Hour)
	require.NoError(t, err)
	got, err := a.Verify(token)
	require.NoError(t, err)
	assert.Equal(t, ada, got)

	refuse := func(why, token string) {
		t.Helper()
		u, err := a.Verify(token)
		assert.Error(t, err, why)
		assert.Empty(t, u, why)
	}
	refuse("a changed token", token[:len(token)-4]+"AAAA")
	refuse("nonsense", "nonsense")

	other := &Auth{Secret: []byte("another-secret-entirely-32-bytes"), Now: a.Now}
	forged, _ := other.Issue(ada, time.Hour)
	refuse("signed with another secret", forged)

	claims := jwt.MapClaims{"sub": "ada", "role": "admin", "exp": now.Add(time.Hour).Unix()}
	unsigned, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	refuse("algorithm none", unsigned)
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(a.Secret)
	refuse("algorithm HS512", hs512)
	delete(claims, "exp")
	eternal, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.Secret)
	refuse("a token without expiry", eternal)

	now = now.Add(61 * time.Minute)
	refuse("an expired token", token)
}
