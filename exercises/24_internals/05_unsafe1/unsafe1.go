// unsafe1: Behind the compiler's back
//
// The package unsafe switches off Go's protection. High-speed libraries use it to
// look at the same memory in two ways without copying it. The price: YOU must
// promise what the compiler can't check any more. Change the bytes behind a
// string, and maps break, or the program crashes.
//
// Rule of thumb: don't. But you will find it in the code of others.
//
// YOUR TASK: do these conversions without any allocation or copy.
//
// Check it:  go run . check unsafe1
// Stuck?     go run . hint unsafe1

package unsafe1

import "math"

// String returns the text in b. The caller promises never to change b again.
func String(b []byte) string {
	return string(b)
}

// Bytes returns the bytes of s. The caller promises never to change them.
func Bytes(s string) []byte {
	return []byte(s)
}

// FloatBytes returns the memory of f as bytes, 8 per number. Changing one changes
// the other.
func FloatBytes(f []float64) []byte {
	var out []byte
	for _, x := range f {
		n := math.Float64bits(x)
		for range 8 {
			out = append(out, byte(n))
			n >>= 8
		}
	}
	return out
}
