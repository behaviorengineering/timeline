package timeline

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/behaviorengineering/timeline/pkg/event"
	"github.com/behaviorengineering/timeline/pkg/timelineerr"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/samples")

const (
	samples = "../../testdata/samples"
	invalid = "../../testdata/invalid/events"
)

func sampleEvents() string { return filepath.Join(samples, "events") }

func loadSampleNames(t *testing.T) map[string]string {
	t.Helper()
	names, err := LoadNames(filepath.Join(samples, "actors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// TestGolden builds the samples and compares every output with the files in testdata/samples. Run
// "go test ./pkg/timeline -update" after a deliberate format change, and update docs/format.md with it.
func TestGolden(t *testing.T) {
	cases := []struct {
		name  string
		names map[string]string
	}{
		{"out-codes", nil},
		{"out-names", loadSampleNames(t)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			golden := filepath.Join(samples, tc.name)
			mode := ModeCheck
			if *update {
				mode = ModeWrite
			}
			res, err := Build(BuildConfig{Events: sampleEvents(), Out: golden, Mode: mode, Options: Options{Names: tc.names}})
			if err != nil {
				t.Fatal(err)
			}
			if !*update && res.Stale() {
				t.Fatalf("golden files differ: changed %v, removed %v; rerun with -update if the change is deliberate", res.Changed, res.Removed)
			}
			want := []string{"timeline.json", "timeline.md", "weeks/INDEX.md", "weeks/2026-W53.md", "weeks/2026-W50.md", "weeks/2026-W49.md"}
			if !reflect.DeepEqual(res.Files, want) {
				t.Fatalf("files %v, want %v", res.Files, want)
			}
		})
	}
}

func TestCollectSkipsAndOrders(t *testing.T) {
	list, err := Collect(sampleEvents(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, e := range list.Entries {
		ids = append(ids, e.ID)
	}
	want := []string{"2027-01-01-holiday-note", "2026-12-07-design-review", "2026-12-04-workshop", "2026-12-02-budget-email", "2026-11-30-kickoff"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids %v, want %v", ids, want)
	}
	if len(list.Undated) != 0 {
		t.Fatalf("undated %v", list.Undated)
	}
}

func TestSortPutsTimedEventsFirstOnADay(t *testing.T) {
	entries := []Entry{
		{ID: "a", Date: "2026-01-01"},
		{ID: "b", Date: "2026-01-01", Time: "09:00"},
		{ID: "c", Date: "2026-01-02"},
		{ID: "d", Date: "2026-01-01", Time: "09:00"},
	}
	SortNewestFirst(entries)
	var got []string
	for _, e := range entries {
		got = append(got, e.ID)
	}
	if want := []string{"c", "d", "b", "a"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBuildWritesThenChecksThenRemovesStaleWeeks(t *testing.T) {
	root := t.TempDir()
	events := filepath.Join(root, "events")
	out := filepath.Join(root, "out")
	copyDir(t, sampleEvents(), events)

	dry, err := Build(BuildConfig{Events: events, Out: out, Mode: ModeDryRun})
	if err != nil {
		t.Fatal(err)
	}
	if len(dry.Changed) != 6 {
		t.Fatalf("dry run would change %v", dry.Changed)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("a dry run must write nothing")
	}

	if _, err := Build(BuildConfig{Events: events, Out: out}); err != nil {
		t.Fatal(err)
	}
	check, err := Build(BuildConfig{Events: events, Out: out, Mode: ModeCheck})
	if err != nil || check.Stale() {
		t.Fatalf("a fresh build should check clean: %+v %v", check, err)
	}

	if err := os.Remove(filepath.Join(events, "new-year", "2027-01-01-holiday-note.md")); err != nil {
		t.Fatal(err)
	}
	check, err = Build(BuildConfig{Events: events, Out: out, Mode: ModeCheck})
	if err != nil {
		t.Fatal(err)
	}
	if !check.Stale() || !reflect.DeepEqual(check.Removed, []string{"weeks/2026-W53.md"}) {
		t.Fatalf("check %+v", check)
	}
	res, err := Build(BuildConfig{Events: events, Out: out})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "weeks", "2026-W53.md")); !os.IsNotExist(err) {
		t.Fatalf("the stale week file should be gone; result %+v", res)
	}
	if _, err := os.Stat(filepath.Join(events, "2026-11-30-kickoff.md")); err != nil {
		t.Fatal("the build must not touch the event files")
	}
}

func TestBuildReportsUndatedFiles(t *testing.T) {
	res, err := Build(BuildConfig{Events: invalid, Out: t.TempDir(), Mode: ModeDryRun})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"2026-02-30-bad-day.md", "no-date.md"}; !reflect.DeepEqual(res.Undated, want) {
		t.Fatalf("undated %v, want %v", res.Undated, want)
	}
}

func TestBuildRefusesAnOutputFolderInsideTheEvents(t *testing.T) {
	events := t.TempDir()
	for _, out := range []string{events, filepath.Join(events, "out")} {
		_, err := Build(BuildConfig{Events: events, Out: out})
		if !timelineerr.Is(err, timelineerr.CodeInvalid) {
			t.Errorf("out %s: want an invalid error, got %v", out, err)
		}
	}
	if _, err := Build(BuildConfig{Events: "", Out: "x"}); !timelineerr.Is(err, timelineerr.CodeInvalid) {
		t.Errorf("an empty events folder should be invalid, got %v", err)
	}
	if _, err := Build(BuildConfig{Events: filepath.Join(events, "missing"), Out: t.TempDir()}); !timelineerr.Is(err, timelineerr.CodeIO) {
		t.Errorf("a missing events folder should be an io error, got %v", err)
	}
}

func TestValidate(t *testing.T) {
	problems, n, err := Validate(invalid, Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []Problem{
		{Path: "2026-02-30-bad-day.md", Message: event.ProblemBadDateLine + ": 2026-02-30"},
		{Path: "2026-02-30-bad-day.md", Message: event.ProblemNoDate},
		{Path: "no-date.md", Message: event.ProblemNoDate},
	}
	if n != 2 || !reflect.DeepEqual(problems, want) {
		t.Fatalf("n %d problems %+v", n, problems)
	}
	problems, n, err = Validate(sampleEvents(), Options{})
	if err != nil || len(problems) != 0 || n != 5 {
		t.Fatalf("samples: n %d problems %v err %v", n, problems, err)
	}
}

type tagger struct{}

func (tagger) Tags(ev *event.Event) []string {
	if strings.Contains(ev.Body, "workshop") {
		return []string{"workshop", "from-tagger"}
	}
	return nil
}

func TestTaggerAddsTagsAfterTheEventsOwn(t *testing.T) {
	list, err := Collect(sampleEvents(), Options{Tagger: tagger{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range list.Entries {
		if e.ID == "2026-12-04-workshop" {
			if want := []string{"workshop", "from-tagger"}; !reflect.DeepEqual(e.Patterns, want) {
				t.Fatalf("patterns %v, want %v", e.Patterns, want)
			}
			return
		}
	}
	t.Fatal("workshop event missing")
}

func TestClipKeepsWholeCharacters(t *testing.T) {
	s := strings.Repeat("é", 400)
	got := clip(s, 320)
	if !strings.HasSuffix(got, "...") || len([]rune(got)) != 320 {
		t.Fatalf("clipped to %d runes", len([]rune(got)))
	}
	if clip("short", 320) != "short" {
		t.Fatal("short text stays whole")
	}
}

func TestWeekOfUsesTheISOYear(t *testing.T) {
	for day, want := range map[string]string{"2027-01-01": "2026-W53", "2026-12-07": "2026-W50", "2026-01-01": "2026-W01"} {
		got, err := WeekOf(day)
		if err != nil || got != want {
			t.Errorf("%s gave %s %v, want %s", day, got, err, want)
		}
	}
	if _, err := WeekOf("not a day"); err == nil {
		t.Error("want an error")
	}
}

func TestRenderEscapesPipesAndHandlesAnEmptyList(t *testing.T) {
	files, err := Render(List{Entries: []Entry{{ID: "a", Title: "A | B\nC", Date: "2026-01-01", Path: "a.md"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(files[1].Data), `| A \| B C |`) {
		t.Fatalf("markdown list:\n%s", files[1].Data)
	}
	files, err = Render(List{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 || !strings.Contains(string(files[0].Data), `"events": []`) {
		t.Fatalf("empty render gave %d files:\n%s", len(files), files[0].Data)
	}
}

func TestLoadNamesAndZoneErrors(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "names.yaml")
	if err := os.WriteFile(bad, []byte("- not a map\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNames(bad); !timelineerr.Is(err, timelineerr.CodeInvalid) {
		t.Errorf("want invalid, got %v", err)
	}
	if _, err := LoadNames(filepath.Join(t.TempDir(), "missing.yaml")); !timelineerr.Is(err, timelineerr.CodeIO) {
		t.Errorf("want io, got %v", err)
	}
	if _, err := LoadZone("Not/AZone"); !timelineerr.Is(err, timelineerr.CodeInvalid) {
		t.Errorf("want invalid, got %v", err)
	}
	if loc, err := LoadZone(""); err != nil || loc.String() != "UTC" {
		t.Errorf("empty zone gave %v %v", loc, err)
	}
}

func TestValidateKnownTodo(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("marked.md", "# Event\n\n<!-- timeline-validate: todo, the date is in the scanned original -->\nNo date line here.\n")
	write("bare-mark.md", "# Event\n\n<!-- timeline-validate: todo -->\nNo date line here.\n")
	write("plain.md", "# Event\n\nNo date line here.\n")

	problems, _, err := Validate(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Problem{}
	for _, p := range problems {
		got[p.Path] = p
	}
	if m := got["marked.md"]; !m.Todo || m.Reason != "the date is in the scanned original" {
		t.Errorf("a mark with a reason should make a known todo, got %+v", m)
	}
	if got["bare-mark.md"].Todo {
		t.Errorf("a mark without a reason must still fail")
	}
	if got["plain.md"].Todo {
		t.Errorf("an unmarked file must still fail")
	}
}
