package samberlo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var sales = []Sale{
	{"Pune", "ada@x.org", 500}, {"Oslo", "bob@x.org", 700}, {"Pune", "cleo@x.org", 250}, {"Oslo", "ada@x.org", 100},
}

func TestTotalByCity(t *testing.T) {
	assert.Equal(t, map[string]int{"Pune": 750, "Oslo": 800}, TotalByCity(sales))
}

func TestBatches(t *testing.T) {
	assert.Equal(t, [][]string{{"ada@x.org", "bob@x.org"}, {"cleo@x.org"}}, Batches(sales, 2))
}
