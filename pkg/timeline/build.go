package timeline

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/behaviorengineering/timeline/pkg/timelineerr"
)

// Mode says what Build does with the files it renders.
type Mode int

// Build modes.
const (
	// ModeWrite writes the files and removes week files no event needs any more.
	ModeWrite Mode = iota
	// ModeCheck writes nothing and reports the files on disk that differ from a fresh build.
	ModeCheck
	// ModeDryRun writes nothing and reports what ModeWrite would change.
	ModeDryRun
)

// BuildConfig is the input to Build.
type BuildConfig struct {
	// Events is the folder of event files, and Out the folder the outputs go in.
	Events string
	Out    string
	Mode   Mode
	// Options are the plug-ins.
	Options Options
}

// Result reports what Build did, or in ModeCheck and ModeDryRun what it would do. Paths are inside Out.
type Result struct {
	// Files are every output path, in render order.
	Files []string
	// Changed are the outputs that are new or whose bytes differ from the copy on disk.
	Changed []string
	// Removed are week files that no event needs any more.
	Removed []string
	// Undated are the event files left out because they have no date, as paths inside Events.
	Undated []string
}

// Stale reports whether the files on disk differ from a fresh build.
func (r Result) Stale() bool { return len(r.Changed) > 0 || len(r.Removed) > 0 }

var weekFileRe = regexp.MustCompile(`^\d{4}-W\d{2}\.md$`)

// Build collects the events, renders the outputs and, in ModeWrite, writes them inside Out. It never writes
// outside Out and never changes an event file.
func Build(cfg BuildConfig) (Result, error) {
	const op = "timeline.Build"
	if strings.TrimSpace(cfg.Events) == "" || strings.TrimSpace(cfg.Out) == "" {
		return Result{}, timelineerr.New(timelineerr.CodeInvalid, op, "both the events folder and the output folder are required")
	}
	if err := checkFolders(cfg.Events, cfg.Out); err != nil {
		return Result{}, err
	}
	list, err := Collect(cfg.Events, cfg.Options)
	if err != nil {
		return Result{}, err
	}
	files, err := Render(list, cfg.Options.Names)
	if err != nil {
		return Result{}, err
	}
	res := Result{Undated: list.Undated}
	for _, f := range files {
		res.Files = append(res.Files, f.Path)
		same, err := sameOnDisk(cfg.Out, f)
		if err != nil {
			return Result{}, err
		}
		if !same {
			res.Changed = append(res.Changed, f.Path)
		}
	}
	res.Removed, err = staleWeeks(cfg.Out, files)
	if err != nil {
		return Result{}, err
	}
	if cfg.Mode != ModeWrite {
		return res, nil
	}
	return res, write(cfg.Out, files, res)
}

// checkFolders refuses an output folder inside the events folder, where the next build would read its own
// Markdown output back as events.
func checkFolders(events, out string) error {
	ev, err := filepath.Abs(events)
	if err != nil {
		return timelineerr.Wrap(err, timelineerr.CodeInvalid, "timeline.Build", "resolve the events folder").WithPath(events)
	}
	o, err := filepath.Abs(out)
	if err != nil {
		return timelineerr.Wrap(err, timelineerr.CodeInvalid, "timeline.Build", "resolve the output folder").WithPath(out)
	}
	if o == ev || strings.HasPrefix(o, ev+string(filepath.Separator)) {
		return timelineerr.New(timelineerr.CodeInvalid, "timeline.Build",
			"the output folder must not be inside the events folder").WithPath(out)
	}
	info, err := os.Stat(ev)
	if err != nil {
		return timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.Build", "open the events folder").WithPath(events)
	}
	if !info.IsDir() {
		return timelineerr.New(timelineerr.CodeInvalid, "timeline.Build", "the events path is not a folder").WithPath(events)
	}
	return nil
}

func sameOnDisk(out string, f File) (bool, error) {
	got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(f.Path))) //nolint:gosec // fixed names inside the output folder
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.Build", "read output").WithPath(f.Path)
	}
	return bytes.Equal(got, f.Data), nil
}

// staleWeeks lists week files in the output folder that the new build does not write.
func staleWeeks(out string, files []File) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(out, WeeksDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.Build", "list week files").WithPath(WeeksDir)
	}
	keep := map[string]bool{}
	for _, f := range files {
		keep[f.Path] = true
	}
	var stale []string
	for _, e := range entries {
		p := WeeksDir + "/" + e.Name()
		if !e.IsDir() && weekFileRe.MatchString(e.Name()) && !keep[p] {
			stale = append(stale, p)
		}
	}
	sort.Strings(stale)
	return stale, nil
}

func write(out string, files []File, res Result) error {
	if err := os.MkdirAll(filepath.Join(out, WeeksDir), 0o750); err != nil {
		return timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.Build", "create the output folder").WithPath(out)
	}
	changed := map[string]bool{}
	for _, p := range res.Changed {
		changed[p] = true
	}
	for _, f := range files {
		if !changed[f.Path] {
			continue
		}
		if err := os.WriteFile(filepath.Join(out, filepath.FromSlash(f.Path)), f.Data, 0o600); err != nil {
			return timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.Build", "write output").WithPath(f.Path)
		}
	}
	for _, p := range res.Removed {
		if err := os.Remove(filepath.Join(out, filepath.FromSlash(p))); err != nil {
			return timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.Build", "remove a stale week file").WithPath(p)
		}
	}
	return nil
}

// Problem is one way an event file breaks the format.
type Problem struct {
	// Path is the file's path inside the events folder.
	Path    string
	Message string
	// Todo is true when the file carries a known-todo mark with a reason. The problem is then reported but does not fail.
	Todo bool
	// Reason is the text of the known-todo mark.
	Reason string
}

// Validate reads the event files in dir and returns every problem, ordered by path. It writes nothing.
func Validate(dir string, opts Options) ([]Problem, int, error) {
	list, err := Collect(dir, opts)
	if err != nil {
		return nil, 0, err
	}
	var problems []Problem
	for _, ev := range list.Files {
		if len(ev.Problems) == 0 {
			continue
		}
		reason, todo := knownTodo(ev.Path)
		for _, msg := range ev.Problems {
			problems = append(problems, Problem{Path: relPath(dir, ev.Path), Message: msg, Todo: todo, Reason: reason})
		}
	}
	sort.SliceStable(problems, func(i, j int) bool { return problems[i].Path < problems[j].Path })
	return problems, len(list.Files), nil
}
