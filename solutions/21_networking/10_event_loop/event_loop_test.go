package eventloop

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func run(rounds ...map[int]string) (lines []string, k *kernel) {
	k = &kernel{rounds: rounds, data: map[int]string{}, left: map[int]bool{}}
	Run(k, func(fd int, line string) { lines = append(lines, fmt.Sprintf("%d:%s", fd, line)) })
	return lines, k
}

func TestManyClients(t *testing.T) {
	lines, k := run(
		map[int]string{4: "hello from four\n", 5: "hel"},
		map[int]string{5: "lo\nsecond line\nthi", 6: "six\n"},
		map[int]string{4: "", 5: "rd\n"},
		map[int]string{5: "", 6: ""},
	)
	assert.Equal(t, []string{"4:hello from four", "5:hello", "5:second line", "6:six", "5:third"}, lines)
	assert.Equal(t, []int{4, 5, 6}, k.closed, "every connection must be closed once")
	assert.Equal(t, 5, k.waits, "ask the kernel once per round, and don't spin")
}

func TestIncompleteLastLine(t *testing.T) {
	lines, k := run(map[int]string{4: "no line break"}, map[int]string{4: ""})
	assert.Empty(t, lines)
	assert.Equal(t, []int{4}, k.closed)
}
