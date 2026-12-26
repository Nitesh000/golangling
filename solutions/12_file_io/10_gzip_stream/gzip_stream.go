// gzip_stream: Squeeze it (one possible solution)

package gzipstream

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
)

var ErrTooBig = errors.New("decompressed data is too big")

// Compress writes src to dst in gzip format. It returns the SHA-256 checksum of
// the ORIGINAL data as hex, so you can check a backup later.
func Compress(dst io.Writer, src io.Reader) (checksum string, err error) {
	zw := gzip.NewWriter(dst)
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(zw, h), src); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil { // writes the end of the gzip data
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Decompress is the reverse. A tiny file can unpack to many gigabytes (a "zip
// bomb"), so it stops with ErrTooBig when there are more than limit bytes.
func Decompress(dst io.Writer, src io.Reader, limit int64) error {
	zr, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer zr.Close()
	n, err := io.Copy(dst, io.LimitReader(zr, limit+1))
	if err != nil {
		return err
	}
	if n > limit {
		return ErrTooBig
	}
	return nil
}
