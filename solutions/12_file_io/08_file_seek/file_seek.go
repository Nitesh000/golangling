// file_seek: Jump around in a file (one possible solution)

package fileseek

import (
	"encoding/binary"
	"io"
	"os"
)

const scoreSize = 8

// ReadScore returns the score of a player. Behind the last player the error is
// io.EOF.
func ReadScore(f *os.File, player int) (uint64, error) {
	buf := make([]byte, scoreSize)
	if _, err := f.ReadAt(buf, int64(player)*scoreSize); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(buf), nil
}

// WriteScore changes the score of one player and leaves the others alone.
func WriteScore(f *os.File, player int, score uint64) error {
	buf := make([]byte, scoreSize)
	binary.BigEndian.PutUint64(buf, score)
	_, err := f.WriteAt(buf, int64(player)*scoreSize)
	return err
}

// Tail returns the last n bytes of a file, or all of it if it is shorter. Handy
// for the end of a log with many gigabytes.
func Tail(path string, n int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if _, err := f.Seek(max(0, info.Size()-n), io.SeekStart); err != nil {
		return "", err
	}
	data, err := io.ReadAll(f)
	return string(data), err
}
