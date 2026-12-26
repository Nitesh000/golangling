// tiny_compiler: A compiler optimisation of your own
//
// A compiler works in steps: text -> tokens -> syntax tree -> optimised -> machine
// code. Go can parse itself: gofmt, go vet and golangci-lint are all built on
// go/ast. So you can write the famous optimisation "constant folding" yourself:
// what is known already doesn't have to be computed at run time.
//
//	60 * 60 * hours  becomes  3600 * hours
//
// YOUR TASK: write Fold.
//
// Check it:  go run . check tiny_compiler
// Stuck?     go run . hint tiny_compiler

package tinycompiler

// Fold computes all parts of an expression that consist only of whole numbers,
// with + - * and /. It keeps everything else, also a division by zero.
// Parentheses around a single number disappear.
func Fold(src string) (string, error) {
	// TODO
	return src, nil
}
