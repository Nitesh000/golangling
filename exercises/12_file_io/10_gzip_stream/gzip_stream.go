// gzip_stream: Squeeze it
//
// Readers and writers fit together like pipes. Data flows through in small
// pieces, so a file of 50 GB needs no more memory than one of 50 KB:
//
//	file -> io.Copy -> gzip -> file
//
// YOUR TASK: compress and decompress. Don't use io.ReadAll: real backups don't
// fit into memory.
//
// Check it:  go run . check gzip_stream
// Stuck?     go run . hint gzip_stream

package gzipstream

import (
	"errors"
	"io"
)

var ErrTooBig = errors.New("decompressed data is too big")

// Compress writes src to dst in gzip format. It returns the SHA-256 checksum of
// the ORIGINAL data as hex, so you can check a backup later.
func Compress(dst io.Writer, src io.Reader) (checksum string, err error) {
	// TODO
	return "", nil
}

// Decompress is the reverse. A tiny file can unpack to many gigabytes (a "zip
// bomb"), so it stops with ErrTooBig when there are more than limit bytes.
func Decompress(dst io.Writer, src io.Reader, limit int64) error {
	// TODO
	return nil
}
