// Package event parses one Markdown event file into an Event, following docs/format.md.
package event

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/behaviorengineering/timeline/pkg/eventdate"
	"github.com/behaviorengineering/timeline/pkg/timelineerr"
	"gopkg.in/yaml.v3"
)

// Front is the "viewer:" block of an event file's front matter. The parser reads Title, Channel, Actors,
// Patterns, Description, Draft and Skip, and keeps the other keys for callers without checking them.
type Front struct {
	Title       string   `yaml:"title"`
	Slug        string   `yaml:"slug"`
	Channel     string   `yaml:"channel"`
	Actors      []string `yaml:"actors"`
	Sender      string   `yaml:"sender"`
	Recipients  []string `yaml:"recipients"`
	People      string   `yaml:"people"`
	Patterns    []string `yaml:"patterns"`
	Evidence    []string `yaml:"evidence"`
	Description string   `yaml:"description"`
	Draft       bool     `yaml:"draft"`
	Skip        bool     `yaml:"skip"`
	EventID     string   `yaml:"event_id,omitempty"`
	Concepts    []string `yaml:"concepts,omitempty"`
	Domains     []string `yaml:"domains,omitempty"`
}

type frontDoc struct {
	Viewer Front `yaml:"viewer"`
}

// Event is one parsed event file.
type Event struct {
	// Path is the path the caller gave, and Filename its last element.
	Path     string
	Filename string
	// Front is the viewer block as written.
	Front Front
	// Markdown is the file's text after the front block.
	Markdown    string
	Title       string
	Date        time.Time
	Channel     string
	Actors      []string
	People      string
	Body        string
	Patterns    []string
	Description string
	// Problems lists the ways the file breaks the format, such as a missing date. It is empty for a skipped file.
	Problems []string
}

// Options sets how Parse reads a file. The zero value reads dates in UTC with DefaultCodes.
type Options struct {
	// Location is the time zone of the file's dates and times; nil means UTC.
	Location *time.Location
	// Codes says which words name actors; nil means DefaultCodes.
	Codes *Codes
	// Related, when not nil, rewrites the Related section of the body.
	Related func(string) string
}

// Problems Parse reports.
const (
	ProblemNoDate      = "no date: add a Date: line or start the file name with YYYY-MM-DD"
	ProblemBadDateLine = "the Date: line names a day that does not exist"
	ProblemBadFront    = "the front block is not valid YAML"
)

var (
	dateLineRe   = regexp.MustCompile(`(?i)^(?:\*\*)?(?:call\s+)?date\s*:\s*(?:\*\*)?\s*(?:\*\*)?\s*(\d{4}-\d{2}-\d{2})`)
	timeLineRe   = regexp.MustCompile(`(?i)^time:\s*(.+)$`)
	peopleLineRe = regexp.MustCompile(`(?i)^people:\s*(.+)$`)
	channelRe    = regexp.MustCompile(`(?i)^(?:location/channel|channel):\s*(.+)$`)
	titleRe      = regexp.MustCompile(`(?i)^#\s*event(?:\s*[\x{2014}-]\s*(.+))?$`)
)

// ParseFile reads and parses the event file at path.
func ParseFile(path string, opts Options) (*Event, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // the caller chooses which event files to read
	if err != nil {
		return nil, timelineerr.Wrap(err, timelineerr.CodeIO, "event.ParseFile", "read event file").WithPath(path)
	}
	return Parse(path, raw, opts), nil
}

// Parse parses the text of the event file at path. It never fails: it records what breaks the format in Problems.
func Parse(path string, raw []byte, opts Options) *Event {
	codes := opts.Codes
	if codes == nil {
		codes = DefaultCodes()
	}
	front, rest, frontErr := splitFront(string(raw))
	ev := &Event{Path: path, Filename: filepath.Base(path), Front: front.Viewer, Markdown: rest}
	if ev.Front.Skip {
		return ev
	}
	if frontErr != nil {
		ev.Problems = append(ev.Problems, ProblemBadFront+": "+frontErr.Error())
	}
	ev.scanLines(rest, opts.Location, codes)
	ev.finish(rest, opts, codes)
	ev.checkDates(string(raw))
	return ev
}

// splitFront separates a leading "---" block from the rest of the text.
func splitFront(body string) (doc frontDoc, rest string, err error) {
	rest = body
	if !strings.HasPrefix(body, "---") {
		return doc, rest, nil
	}
	parts := strings.SplitN(body, "\n---", 2)
	if len(parts) != 2 {
		return doc, rest, nil
	}
	fm := strings.TrimSpace(strings.TrimPrefix(parts[0], "---"))
	err = yaml.Unmarshal([]byte(fm), &doc)
	rest = strings.TrimPrefix(parts[1], "\n")
	rest = strings.TrimPrefix(rest, "---")
	rest = strings.TrimSpace(rest)
	return doc, rest, err
}

// scanLines reads the heading and the labelled lines.
func (ev *Event) scanLines(rest string, loc *time.Location, codes *Codes) {
	for _, line := range strings.Split(rest, "\n") {
		line = strings.TrimSpace(line)
		if m := titleRe.FindStringSubmatch(line); len(m) > 0 {
			if t := strings.TrimSpace(m[1]); t != "" {
				ev.Title = t
			}
			continue
		}
		if m := dateLineRe.FindStringSubmatch(line); len(m) > 0 {
			ev.readDateLine(loc, line, m[1])
			continue
		}
		if m := timeLineRe.FindStringSubmatch(line); len(m) > 0 {
			ev.readTimeLine(loc, m[1])
		}
		if m := peopleLineRe.FindStringSubmatch(line); len(m) > 0 {
			ev.People = strings.TrimSpace(m[1])
			ev.Actors = append(ev.Actors, codes.FromPeople(m[1])...)
			continue
		}
		if m := channelRe.FindStringSubmatch(line); len(m) > 0 {
			ev.Channel = NormalizeChannel(m[1])
		}
	}
}

func (ev *Event) readDateLine(loc *time.Location, line, day string) {
	if ht, ok := eventdate.ParseMailHeaderDateTime(loc, line); ok {
		ev.Date = ht
		return
	}
	t, err := eventdate.ParseCalendarDate(loc, day)
	if err != nil {
		ev.Problems = append(ev.Problems, ProblemBadDateLine+": "+day)
		return
	}
	ev.Date = t
}

// readTimeLine adds a wall-clock time to a date read earlier; a Time line before any date is ignored.
func (ev *Event) readTimeLine(loc *time.Location, clock string) {
	if ev.Date.IsZero() {
		return
	}
	if t, ok := eventdate.CombineDateClock(loc, eventdate.CalendarDay(loc, ev.Date), clock); ok {
		ev.Date = t
	}
}

// finish applies the fallbacks and the front block, in the order docs/format.md describes.
func (ev *Event) finish(rest string, opts Options, codes *Codes) {
	if ev.Title == "" {
		ev.Title = strings.TrimSuffix(ev.Filename, filepath.Ext(ev.Filename))
	}
	if ev.Date.IsZero() {
		ev.Date = dateFromFilename(ev.Filename, opts.Location)
	}
	if ev.Date.IsZero() {
		ev.Problems = append(ev.Problems, ProblemNoDate)
	}
	if ev.Channel == "" {
		ev.Channel = InferChannel(rest)
	}
	ev.Actors = Unique(append(ev.Actors, ev.Front.Actors...))
	ev.Actors = Unique(append(ev.Actors, codes.fromActorsSection(rest)...))
	ev.Body = BuildBody(rest, opts.Related)
	ev.Patterns = Unique(ev.Front.Patterns)

	if ev.Front.Title != "" {
		ev.Title = ev.Front.Title
	}
	if ev.Front.Channel != "" {
		ev.Channel = NormalizeChannel(ev.Front.Channel)
	}
	if ev.Front.Description != "" {
		ev.Description = ev.Front.Description
	}
}

// dateFromFilename reads a YYYY-MM-DD prefix on a file name, or gives the zero time.
func dateFromFilename(name string, loc *time.Location) time.Time {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if len(base) < 10 || base[4] != '-' || base[7] != '-' || strings.HasPrefix(base, "TBD") {
		return time.Time{}
	}
	t, err := eventdate.ParseCalendarDate(loc, base[:10])
	if err != nil {
		return time.Time{}
	}
	return t
}

// ID returns the event's id, its file name without the extension.
func (ev *Event) ID() string {
	return strings.TrimSuffix(ev.Filename, filepath.Ext(ev.Filename))
}

// Unique trims each string and returns them in order with blanks and repeats removed.
func Unique(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
