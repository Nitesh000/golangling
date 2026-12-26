// file_seek: Jump around in a file
//
// You don't have to read a file from start to end. If you know where something
// is, go straight there. Databases work this way.
//
// The arcade's score file has no text, only numbers of 8 bytes each: first the
// score of player 0, then player 1, and so on. encoding/binary turns numbers
// into bytes and back:
//
//	binary.BigEndian.PutUint64(buf, 1500)
//	n := binary.BigEndian.Uint64(buf)
//
// YOUR TASK: write the three functions without reading the whole file.
//
// Check it:  go run . check file_seek
// Stuck?     go run . hint file_seek

package fileseek

import "os"

const scoreSize = 8

// ReadScore returns the score of a player. Behind the last player the error is
// io.EOF.
func ReadScore(f *os.File, player int) (uint64, error) {
	// TODO
	return 0, nil
}

// WriteScore changes the score of one player and leaves the others alone.
func WriteScore(f *os.File, player int, score uint64) error {
	// TODO
	return nil
}

// Tail returns the last n bytes of a file, or all of it if it is shorter. Handy
// for the end of a log with many gigabytes.
func Tail(path string, n int64) (string, error) {
	// TODO
	return "", nil
}
