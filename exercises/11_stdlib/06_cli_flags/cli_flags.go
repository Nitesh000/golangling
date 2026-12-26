// cli_flags: Checkpoint: your own grep
//
// Checkpoint! Write a small grep. To keep it testable, all the work happens in
// Run, which gets its inputs and outputs as parameters. A real main would be
// just one line:
//
//	os.Exit(Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
//
// YOUR TASK: write Run.
//
//	minigrep [-i] [-n] [-c] word   (reads from stdin)
//
//	-i  ignore upper and lower case
//	-n  put the line number in front: "3:the line"
//	-c  print only the number of matching lines
//
// Exit codes: 0 if something matched, 1 if nothing did, 2 for wrong usage
// (unknown flag, or not exactly one word), with a message on stderr.
//
// Check it:  go run . check cli_flags
// Stuck?     go run . hint cli_flags

package cliflags

import "io"

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	// TODO
	return 0
}
