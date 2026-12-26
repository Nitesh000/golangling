// cobra1: cobra: a CLI like kubectl
//
// cobra gives you subcommands, flags, help texts and shell completion.
//
// YOUR TASK: build a tool with two commands.
//
//	tool greet Ada                 Hello, Ada!
//	tool greet Ada --shout         HELLO, ADA!       (short: -s)
//	tool greet Ada --times 2       prints it twice   (short: -t, default 1)
//	tool add 1 2 3                 6                 (at least one number)
//
// Check it:  go run . check cobra1
// Stuck?     go run . hint cobra1

package cobra1

import "github.com/spf13/cobra"

func NewRoot() *cobra.Command {
	root := &cobra.Command{Use: "tool", Short: "A small example tool", SilenceUsage: true}
	// TODO
	return root
}
