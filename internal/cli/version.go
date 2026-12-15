package cli

import (
	"runtime/debug"

	"github.com/spf13/cobra"
)

// version is stamped by GoReleaser through -ldflags -X.
var version = ""

// Version returns the release identity: the stamped tag, the module version from go install, or "dev".
func Version() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the release version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			writeln(cmd.OutOrStdout(), "timeline "+Version())
			return nil
		},
	}
}
