// cobra1: cobra: a CLI like kubectl (one possible solution)

package cobra1

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func NewRoot() *cobra.Command {
	root := &cobra.Command{Use: "tool", Short: "A small example tool", SilenceUsage: true}
	root.AddCommand(newGreet(), newAdd())
	return root
}

func newGreet() *cobra.Command {
	var (
		shout bool
		times int
	)
	cmd := &cobra.Command{
		Use:   "greet <name>",
		Short: "Say hello",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := "Hello, " + args[0] + "!"
			if shout {
				msg = strings.ToUpper(msg)
			}
			for range times {
				fmt.Fprintln(cmd.OutOrStdout(), msg)
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&shout, "shout", "s", false, "use capital letters")
	cmd.Flags().IntVarP(&times, "times", "t", 1, "how often")
	return cmd
}

func newAdd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <number>...",
		Short: "Add numbers",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sum := 0
			for _, a := range args {
				n, err := strconv.Atoi(a)
				if err != nil {
					return fmt.Errorf("%q is not a number", a)
				}
				sum += n
			}
			fmt.Fprintln(cmd.OutOrStdout(), sum)
			return nil
		},
	}
}
