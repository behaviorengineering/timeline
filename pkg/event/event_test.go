package event

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const emDash = string(rune(0x2014))

func sydney(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestParseReadsTheLabelledLines(t *testing.T) {
	raw := `---
viewer:
  patterns: [planning, planning, review]
---

# Event - Kickoff

Date: 2026-11-30 (Monday)
Time: 10:00 AM
People: Ana Ruiz (ANA), BEN, someone else
Location/Channel: Meeting room 2

## What happened

Ana opened the project.

## Next action

Not part of the body.
`
	ev := Parse("events/2026-11-30-kickoff.md", []byte(raw), Options{Location: sydney(t)})
	if ev.Title != "Kickoff" {
		t.Errorf("title %q", ev.Title)
	}
	if got := ev.Date.Format(time.RFC3339); got != "2026-11-30T10:00:00+11:00" {
		t.Errorf("date %s", got)
	}
	if ev.Channel != "meeting" {
		t.Errorf("channel %q", ev.Channel)
	}
	if want := []string{"ANA", "BEN"}; !reflect.DeepEqual(ev.Actors, want) {
		t.Errorf("actors %v, want %v", ev.Actors, want)
	}
	if ev.People != "Ana Ruiz (ANA), BEN, someone else" {
		t.Errorf("people %q", ev.People)
	}
	if want := []string{"planning", "review"}; !reflect.DeepEqual(ev.Patterns, want) {
		t.Errorf("patterns %v", ev.Patterns)
	}
	if ev.Body != "Ana opened the project." {
		t.Errorf("body %q", ev.Body)
	}
	if ev.ID() != "2026-11-30-kickoff" || ev.Filename != "2026-11-30-kickoff.md" {
		t.Errorf("id %q filename %q", ev.ID(), ev.Filename)
	}
	if len(ev.Problems) != 0 {
		t.Errorf("problems %v", ev.Problems)
	}
}

func TestTheFrontBlockWinsOverTheBody(t *testing.T) {
	raw := `---
viewer:
  title: From the front block
  channel: email
  description: One line.
  actors: [CARA]
---
# Event - From the heading
Date: 2026-12-01
Channel: Slack
People: ANA
`
	ev := Parse("x.md", []byte(raw), Options{})
	if ev.Title != "From the front block" || ev.Channel != "email" || ev.Description != "One line." {
		t.Fatalf("got title %q channel %q description %q", ev.Title, ev.Channel, ev.Description)
	}
	if want := []string{"ANA", "CARA"}; !reflect.DeepEqual(ev.Actors, want) {
		t.Errorf("actors %v, want %v", ev.Actors, want)
	}
}

func TestTheActorsSectionAddsCodes(t *testing.T) {
	raw := "Date: 2026-06-15\n\n## What happened\n\nA consult.\n\n## Actors\n\n- TEAM-LEAD\n- ANA, BEN\n"
	ev := Parse("2026-06-15-test.md", []byte(raw), Options{})
	if want := []string{"TEAM-LEAD", "ANA", "BEN"}; !reflect.DeepEqual(ev.Actors, want) {
		t.Fatalf("actors %v, want %v", ev.Actors, want)
	}
}

func TestPassThroughKeysStayOnTheFrontBlock(t *testing.T) {
	raw := `---
viewer:
  title: Lodge
  event_id: id-1
  concepts: [concept-a]
  domains: [legal]
  evidence: [files/a.txt]
---
# Event
Date: 2026-07-15
`
	ev := Parse("2026-07-15-event.md", []byte(raw), Options{})
	f := ev.Front
	if f.EventID != "id-1" || !reflect.DeepEqual(f.Concepts, []string{"concept-a"}) ||
		!reflect.DeepEqual(f.Domains, []string{"legal"}) || !reflect.DeepEqual(f.Evidence, []string{"files/a.txt"}) {
		t.Fatalf("front %+v", f)
	}
}

func TestTheDateFallsBackToTheFileName(t *testing.T) {
	ev := Parse("2026-12-07-review.md", []byte("Time: 9:15 AM\n\n## What happened\n\nNotes.\n"), Options{})
	if got := ev.Date.Format("2006-01-02 15:04"); got != "2026-12-07 00:00" {
		t.Fatalf("date %s: a Time line before any date is ignored", got)
	}
	if ev.Title != "2026-12-07-review" {
		t.Errorf("title %q", ev.Title)
	}
}

func TestProblems(t *testing.T) {
	cases := []struct {
		name, path, raw string
		want            []string
	}{
		{"no date", "note.md", "# Event\n", []string{ProblemNoDate}},
		{"impossible day", "note.md", "Date: 2026-02-30\n", []string{ProblemBadDateLine + ": 2026-02-30", ProblemNoDate}},
		{"impossible day in the name too", "2026-02-30-x.md", "Date: 2026-02-30\n", []string{ProblemBadDateLine + ": 2026-02-30", ProblemNoDate}},
		{"bad front block", "2026-01-01-x.md", "---\nviewer: [\n---\n# Event\n", nil},
		{"TBD prefix is not a date", "TBD-2026-01-01.md", "# Event\n", []string{ProblemNoDate}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := Parse(tc.path, []byte(tc.raw), Options{})
			if tc.name == "bad front block" {
				if len(ev.Problems) != 1 || !strings.HasPrefix(ev.Problems[0], ProblemBadFront) {
					t.Fatalf("problems %v", ev.Problems)
				}
				return
			}
			if !reflect.DeepEqual(ev.Problems, tc.want) {
				t.Fatalf("problems %v, want %v", ev.Problems, tc.want)
			}
		})
	}
}

func TestSkipStopsParsing(t *testing.T) {
	ev := Parse("x.md", []byte("---\nviewer:\n  skip: true\n---\n# Event - Skipped\n"), Options{})
	if !ev.Front.Skip || ev.Title != "" || len(ev.Problems) != 0 {
		t.Fatalf("got %+v", ev)
	}
}

func TestEmDashHeadingAndMailHeaderDate(t *testing.T) {
	raw := "# Event " + emDash + " Late email\n\nDate: **2026-06-05 (Friday) late night** " + emDash +
		" mail headers **Sat 2026-06-06 00:09**\n"
	ev := Parse("x.md", []byte(raw), Options{Location: sydney(t)})
	if ev.Title != "Late email" {
		t.Errorf("title %q", ev.Title)
	}
	if got := ev.Date.Format(time.RFC3339); got != "2026-06-06T00:09:00+10:00" {
		t.Errorf("date %s", got)
	}
}

func TestBodyKeepsFourSectionsAndTheRelatedHook(t *testing.T) {
	raw := "Date: 2026-01-01\n\n## What happened\n\nLead.\n\n## Why It Matters\n\nStakes.\n\n## Gap\n\nOpen.\n\n## Related\n\n`a.md`\n"
	ev := Parse("x.md", []byte(raw), Options{Related: strings.ToUpper})
	want := "Lead.\n\n## Why it matters\n\nStakes.\n\n## Related\n\n`A.MD`"
	if ev.Body != want {
		t.Fatalf("body %q, want %q", ev.Body, want)
	}
}

func TestChannelIsInferredFromTheBody(t *testing.T) {
	for raw, want := range map[string]string{
		"Date: 2026-01-01\nWe had a phone call.\n":       "call",
		"Date: 2026-01-01\nShe sent an e-mail.\n":        "email",
		"Date: 2026-01-01\nA note in Microsoft Teams.\n": "teams",
		"Date: 2026-01-01\nA WhatsApp message.\n":        "slack",
		"Date: 2026-01-01\nThe weekly meeting.\n":        "meeting",
		"Date: 2026-01-01\nA letter.\n":                  "other",
	} {
		if got := Parse("x.md", []byte(raw), Options{}).Channel; got != want {
			t.Errorf("%q gave %q, want %q", raw, got, want)
		}
	}
}

func TestAHostCanPassItsOwnCodeRule(t *testing.T) {
	codes, err := NewCodes(`(?:PERSON-[A-Z]+|ME)`, func(part string) string {
		if strings.HasPrefix(part, "PERSON-") || part == "ME" {
			return part
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	ev := Parse("x.md", []byte("Date: 2026-01-01\nPeople: ME, PERSON-ANA, Ben (PERSON-BEN), CARA\n"), Options{Codes: codes})
	if want := []string{"ME", "PERSON-ANA"}; !reflect.DeepEqual(ev.Actors, want) {
		t.Fatalf("actors %v, want %v", ev.Actors, want)
	}
	names := map[string]string{"PERSON-BEN": "Ben Okafor", "ME": "Me"}
	if got := codes.ExpandNames("ME met Ben (PERSON-BEN) and PERSON-BEN's team", names); got != "Me met Ben and Ben Okafor's team" {
		t.Fatalf("expanded %q", got)
	}
}

func TestNewCodesRejectsABadPattern(t *testing.T) {
	if _, err := NewCodes(`(`, nil); err == nil {
		t.Fatal("want an error")
	}
}

func TestDisplayNames(t *testing.T) {
	names := map[string]string{"ANA": "Ana Ruiz", "BEN": "Ben Okafor"}
	got := DisplayNames([]string{"ANA", "BEN", "ANA", "CARA", " "}, names)
	if want := []string{"Ana Ruiz", "Ben Okafor", "CARA"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if DisplayNames(nil, names) != nil {
		t.Fatal("no codes gives nil")
	}
}

func TestExpandNamesWithoutNamesKeepsTheText(t *testing.T) {
	if got := DefaultCodes().ExpandNames("Ana (ANA)", nil); got != "Ana (ANA)" {
		t.Fatalf("got %q", got)
	}
}

func TestParseFileReadsFromDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "2026-01-01-a.md")
	if err := os.WriteFile(path, []byte("# Event - A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, err := ParseFile(path, Options{})
	if err != nil || ev.Title != "A" || ev.Path != path {
		t.Fatalf("ev %+v err %v", ev, err)
	}
	if _, err := ParseFile(filepath.Join(t.TempDir(), "missing.md"), Options{}); err == nil {
		t.Fatal("a missing file should fail")
	}
}

func TestNormalizeChannel(t *testing.T) {
	for in, want := range map[string]string{
		"Video call": "call", "phone": "call", "E-mail": "email", "MS Teams": "teams",
		"WhatsApp": "slack", "Meeting room 2": "meeting", "written note": "written", "post": "other",
	} {
		if got := NormalizeChannel(in); got != want {
			t.Errorf("%q gave %q, want %q", in, got, want)
		}
	}
}
