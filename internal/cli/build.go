package cli

import (
	"fmt"
	"io"

	"github.com/behaviorengineering/timeline/pkg/timeline"
	"github.com/spf13/cobra"
)

// errStale makes build --check exit non-zero after it has listed the stale files.
type errStale struct{}

func (errStale) Error() string { return "the outputs are stale; run timeline build" }

// errProblems makes validate exit non-zero after it has listed the problems.
type errProblems struct{ n int }

func (e errProblems) Error() string { return fmt.Sprintf("%d problem(s) found", e.n) }

type commonFlags struct {
	events string
	zone   string
	actors string
}

func (f *commonFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.events, "events", "", "folder of event files (required)")
	cmd.Flags().StringVar(&f.zone, "zone", "", "IANA time zone of the event dates (default UTC)")
	cmd.Flags().StringVar(&f.actors, "actors", "", "YAML file mapping actor codes to display names (default: show the codes)")
}

func (f *commonFlags) options() (timeline.Options, error) {
	if f.events == "" {
		return timeline.Options{}, usageError{msg: "--events is required"}
	}
	loc, err := timeline.LoadZone(f.zone)
	if err != nil {
		return timeline.Options{}, err
	}
	opts := timeline.Options{Location: loc}
	if f.actors != "" {
		if opts.Names, err = timeline.LoadNames(f.actors); err != nil {
			return timeline.Options{}, err
		}
	}
	return opts, nil
}

func newBuildCmd() *cobra.Command {
	var flags commonFlags
	var out string
	var check, dryRun bool
	cmd := &cobra.Command{
		Use:   "build --events DIR --out DIR",
		Short: "Write timeline.json, timeline.md and the week files into the output folder",
		Long: `Build reads the event files and writes timeline.json, timeline.md, weeks/YYYY-Www.md and
weeks/INDEX.md inside --out. It writes only files whose bytes change, removes week files no event
needs, and never changes the event files. The format is in docs/format.md.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if out == "" {
				return usageError{msg: "--out is required"}
			}
			if check && dryRun {
				return usageError{msg: "--check and --dry-run cannot be used together"}
			}
			opts, err := flags.options()
			if err != nil {
				return err
			}
			mode := timeline.ModeWrite
			switch {
			case check:
				mode = timeline.ModeCheck
			case dryRun:
				mode = timeline.ModeDryRun
			}
			res, err := timeline.Build(timeline.BuildConfig{Events: flags.events, Out: out, Mode: mode, Options: opts})
			if err != nil {
				return err
			}
			reportUndated(cmd.ErrOrStderr(), res.Undated)
			return reportBuild(cmd.OutOrStdout(), out, mode, res)
		},
	}
	flags.register(cmd)
	cmd.Flags().StringVar(&out, "out", "", "folder to write the outputs in (required)")
	cmd.Flags().BoolVar(&check, "check", false, "write nothing; exit 1 when the files on disk differ from a fresh build")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "write nothing; list the files a build would change")
	return cmd
}

func reportUndated(w io.Writer, undated []string) {
	if len(undated) == 0 {
		return
	}
	writeln(w, fmt.Sprintf("Left out %d file(s) with no date:", len(undated)))
	for _, p := range undated {
		writeln(w, "  "+p)
	}
}

func reportBuild(w io.Writer, out string, mode timeline.Mode, res timeline.Result) error {
	switch mode {
	case timeline.ModeCheck:
		if !res.Stale() {
			writeln(w, fmt.Sprintf("Up to date: %d file(s) in %s match a fresh build.", len(res.Files), out))
			return nil
		}
		writeList(w, "Stale", res.Changed)
		writeList(w, "No longer needed", res.Removed)
		return errStale{}
	case timeline.ModeDryRun:
		if !res.Stale() {
			writeln(w, fmt.Sprintf("Nothing to change: %d file(s) in %s are up to date.", len(res.Files), out))
			return nil
		}
		writeList(w, "Would write", res.Changed)
		writeList(w, "Would remove", res.Removed)
		return nil
	case timeline.ModeWrite:
		writeln(w, fmt.Sprintf("Built %d file(s) in %s: %d written, %d removed.", len(res.Files), out, len(res.Changed), len(res.Removed)))
		return nil
	}
	return nil
}

func writeList(w io.Writer, heading string, paths []string) {
	if len(paths) == 0 {
		return
	}
	writeln(w, heading)
	for _, p := range paths {
		writeln(w, "  "+p)
	}
}

func newValidateCmd() *cobra.Command {
	var flags commonFlags
	cmd := &cobra.Command{
		Use:   "validate --events DIR",
		Short: "Report event files that break the format; writes nothing",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts, err := flags.options()
			if err != nil {
				return err
			}
			problems, n, err := timeline.Validate(flags.events, opts)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			failing, todos := 0, 0
			for _, p := range problems {
				if p.Todo {
					todos++
					writeln(w, p.Path+": known todo ("+p.Reason+"): "+p.Message)
					continue
				}
				failing++
				writeln(w, p.Path+": "+p.Message)
			}
			if failing > 0 {
				return errProblems{n: failing}
			}
			if todos > 0 {
				writeln(w, fmt.Sprintf("No failures in %d event file(s); %d known todo(s) remain.", n, todos))
				return nil
			}
			writeln(w, fmt.Sprintf("All %d event file(s) follow the format.", n))
			return nil
		},
	}
	flags.register(cmd)
	return cmd
}
