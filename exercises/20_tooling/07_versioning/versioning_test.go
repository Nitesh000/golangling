package versioning

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompare(t *testing.T) {
	inOrder := []string{"v0.9.0", "v1.0.0-alpha", "v1.0.0-beta", "v1.0.0", "v1.2.3", "v1.9.0", "v1.10.0", "v2.0.0"}
	for i, a := range inOrder {
		for j, b := range inOrder {
			got := Compare(a, b)
			assert.Truef(t, (got < 0) == (i < j) && (got > 0) == (i > j), "Compare(%s, %s) = %d", a, b, got)
		}
	}
}

func TestNextVersion(t *testing.T) {
	assert.Equal(t, "v1.4.3", NextVersion("v1.4.2", Fix))
	assert.Equal(t, "v1.5.0", NextVersion("v1.4.2", Feature))
	assert.Equal(t, "v2.0.0", NextVersion("v1.4.2", Breaking))
	assert.Equal(t, "v0.4.0", NextVersion("v0.3.7", Breaking))
}

func TestBuildList(t *testing.T) {
	got := BuildList(map[string][]string{
		"main":         {"web@v1.0.0", "db@v1.1.0"},
		"web@v1.0.0":   {"yaml@v1.2.0", "log@v1.0.0"},
		"db@v1.1.0":    {"yaml@v1.10.0", "web@v1.0.0"},
		"yaml@v1.2.0":  {"log@v1.3.0"},
		"yaml@v1.99.0": {"evil@v6.6.6"}, // exists, but nobody asked for it
	})
	assert.Equal(t, map[string]string{"web": "v1.0.0", "db": "v1.1.0", "yaml": "v1.10.0", "log": "v1.3.0"}, got)
}

func TestCycle(t *testing.T) {
	got := BuildList(map[string][]string{
		"main": {"a@v1.0.0"}, "a@v1.0.0": {"b@v1.0.0"}, "b@v1.0.0": {"a@v1.1.0"}, "a@v1.1.0": {"b@v1.0.0"},
	})
	assert.Equal(t, map[string]string{"a": "v1.1.0", "b": "v1.0.0"}, got)
}
