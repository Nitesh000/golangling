package exported

import (
	"testing"

	"github.com/Nitesh000/golangling/solutions/08_packages/01_exported/coffee"
)

func TestMorning(t *testing.T) {
	if drink, cost := Morning(); drink != "strong coffee" || cost != 6 {
		t.Errorf("Morning() = %q, %d, want %q, 6", drink, cost, "strong coffee")
	}
	if drink, _ := coffee.Brew(coffee.Order{Cups: 1}); drink != "coffee" {
		t.Errorf("a normal order gives %q, want %q", drink, "coffee")
	}
}
