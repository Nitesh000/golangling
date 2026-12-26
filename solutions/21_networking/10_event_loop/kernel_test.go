package eventloop

import (
	"fmt"
	"slices"
)

// kernel is a very small operating system. Each round delivers some data.
type kernel struct {
	rounds []map[int]string // "" means that the client leaves
	data   map[int]string
	left   map[int]bool
	closed []int
	waits  int
}

func (k *kernel) Wait() []int {
	k.waits++
	if len(k.rounds) == 0 {
		return nil
	}
	round := k.rounds[0]
	k.rounds = k.rounds[1:]
	var ready []int
	for fd, text := range round {
		k.data[fd] += text
		k.left[fd] = k.left[fd] || text == ""
		ready = append(ready, fd)
	}
	slices.Sort(ready)
	return ready
}

func (k *kernel) Read(fd int, buf []byte) (int, error) {
	if slices.Contains(k.closed, fd) {
		panic(fmt.Sprintf("read from the closed descriptor %d", fd))
	}
	n := copy(buf, k.data[fd])
	k.data[fd] = k.data[fd][n:]
	if n == 0 && !k.left[fd] {
		return 0, ErrAgain
	}
	return n, nil
}

func (k *kernel) Close(fd int) { k.closed = append(k.closed, fd) }
