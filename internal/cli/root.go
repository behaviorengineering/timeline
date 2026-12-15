// Package cli wires the timeline command tree.
package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Exit codes the command returns.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// usageError marks a failure the operator fixes by changing the command line.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

// Run executes the command tree with args and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	root := newRoot(stdout, stderr)
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return exitOK
	}
	writeln(stderr, "timeline: "+err.Error())
	var ue usageError
	if errors.As(err, &ue) {
		writeln(stderr, "Run 'timeline help' for the command list.")
		return exitUsage
	}
	return exitError
}

func newRoot(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "timeline",
		Short:         "Build a newest-first list and an ISO-week log from dated event files",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usageError{msg: fmt.Sprintf("unknown command %q", args[0])}
			}
			return writeGuide(cmd.OutOrStdout())
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return usageError{msg: err.Error()}
	})
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(newBuildCmd(), newValidateCmd(), newVersionCmd())
	return root
}

// writeln writes one line and its newline, so long output never runs together.
func writeln(w io.Writer, line string) {
	_, _ = fmt.Fprintln(w, line) //nolint:errcheck // terminal output; nothing to recover
}
