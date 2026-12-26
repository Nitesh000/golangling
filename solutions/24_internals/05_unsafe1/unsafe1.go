// unsafe1: Behind the compiler's back (one possible solution)

package unsafe1

import "unsafe"

// String returns the text in b. The caller promises never to change b again.
func String(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// Bytes returns the bytes of s. The caller promises never to change them.
func Bytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// FloatBytes returns the memory of f as bytes, 8 per number. Changing one changes
// the other.
func FloatBytes(f []float64) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(f))), len(f)*8)
}
