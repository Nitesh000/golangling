// cli_flags: Checkpoint: your own grep (one possible solution)

package cliflags

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"strings"
)

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("minigrep", flag.ContinueOnError)
	fs.SetOutput(stderr)
	ignore := fs.Bool("i", false, "ignore upper and lower case")
	number := fs.Bool("n", false, "print line numbers")
	count := fs.Bool("c", false, "print only the number of matching lines")
	if err := fs.Parse(args); err != nil {
		return 2 // fs has already explained the problem
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: minigrep [-i] [-n] [-c] word")
		return 2
	}
	word := fs.Arg(0)
	if *ignore {
		word = strings.ToLower(word)
	}

	matches := 0
	sc := bufio.NewScanner(stdin)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		hay := line
		if *ignore {
			hay = strings.ToLower(line)
		}
		if !strings.Contains(hay, word) {
			continue
		}
		matches++
		switch {
		case *count:
		case *number:
			fmt.Fprintf(stdout, "%d:%s\n", n, line)
		default:
			fmt.Fprintln(stdout, line)
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(stderr, "minigrep:", err)
		return 2
	}
	if *count {
		fmt.Fprintln(stdout, matches)
	}
	if matches == 0 {
		return 1
	}
	return 0
}
