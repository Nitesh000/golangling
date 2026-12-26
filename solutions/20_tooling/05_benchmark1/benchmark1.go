package benchmark1

import (
	"fmt"
	"time"
)

var loads, searches int

// LoadWords returns a big word list. It takes its time.
func LoadWords() []string {
	loads++
	time.Sleep(2 * time.Millisecond)
	words := make([]string, 1000)
	for i := range words {
		words[i] = fmt.Sprint("word", i)
	}
	return words
}

func Contains(words []string, w string) bool {
	searches++
	for _, x := range words {
		if x == w {
			return true
		}
	}
	return false
}
