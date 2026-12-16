package event

import (
	"strings"
	"testing"
)

func problemsWith(ev *Event, prefix string) []string {
	var out []string
	for _, p := range ev.Problems {
		if strings.HasPrefix(p, prefix) {
			out = append(out, p)
		}
	}
	return out
}

func TestParseReportsWrongWeekday(t *testing.T) {
	raw := "---\nviewer:\n  title: Review\n---\n\n# Event\n\nDate: 2026-12-04 (Thursday)\n\n## What happened\n\nNotes.\n"
	ev := Parse("2026-12-04-review.md", []byte(raw), Options{})
	got := problemsWith(ev, ProblemWeekday)
	want := ProblemWeekday + ": line 8: 2026-12-04 (Thursday) is a Friday"
	if len(got) != 1 || got[0] != want {
		t.Fatalf("weekday problems = %q; want [%q]", got, want)
	}
}

func TestParseFileDate(t *testing.T) {
	cases := []struct {
		name, file, header string
		flagged            bool
	}{
		{"matches the Date line", "2026-12-04-a.md", "Date: 2026-12-04 (Friday)", false},
		{"differs from the Date line", "2026-12-03-a.md", "Date: 2026-12-04 (Friday)", true},
		{"inside a range", "2026-12-03-a.md", "Date: 2026-12-01 to 2026-12-05", false},
		{"inside a dashed range", "2026-12-03-a.md", "Date: 2026-12-01 " + string(rune(0x2013)) + " 2026-12-05", false},
		{"outside a range", "2026-12-09-a.md", "Date: 2026-12-01 to 2026-12-05", true},
		{"no date in the header", "2026-12-03-a.md", "Time: 9:00 AM", false},
		{"corrected date", "2026-12-03-a.md", "Date: 2026-12-04 (Friday), corrected date", false},
		{"note about the file name", "2026-12-03-a.md", "Date: 2026-12-04\nFile name: kept for links", false},
		{"no date in the file name", "review.md", "Date: 2026-12-04", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw := "# Event\n\n" + c.header + "\n\n## What happened\n\nOn 2026-12-03 we met.\n"
			got := problemsWith(Parse(c.file, []byte(raw), Options{}), ProblemFileDate)
			if (len(got) == 1) != c.flagged || len(got) > 1 {
				t.Fatalf("file date problems = %q; want flagged=%v", got, c.flagged)
			}
		})
	}
}

func TestParseFileDateMessage(t *testing.T) {
	raw := "Date: 2026-12-04\nAlso 2026-12-04\n\n## What happened\n\nNotes.\n"
	got := problemsWith(Parse("2026-12-03-a.md", []byte(raw), Options{}), ProblemFileDate)
	if len(got) != 1 || !strings.Contains(got[0], "the file name says 2026-12-03, the header names 2026-12-04;") {
		t.Fatalf("message = %q", got)
	}
}

func TestParseSkippedFileHasNoDateProblems(t *testing.T) {
	raw := "---\nviewer:\n  skip: true\n---\n\nDate: 2026-12-04 (Monday)\n"
	if ev := Parse("2026-12-03-a.md", []byte(raw), Options{}); len(ev.Problems) != 0 {
		t.Fatalf("problems = %q; want none", ev.Problems)
	}
}
