// Package timeline builds the newest-first list, the ISO-week files and their index from a folder of event
// files, following docs/format.md. Hosts plug in display names, a time zone and a pattern tagger.
package timeline

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/behaviorengineering/timeline/pkg/event"
	"github.com/behaviorengineering/timeline/pkg/eventdate"
	"github.com/behaviorengineering/timeline/pkg/timelineerr"
)

// Tagger adds pattern tags to an event, such as tags a host derives from its own taxonomy.
type Tagger interface {
	// Tags returns the tags for ev. The list keeps the event's own tags first and drops repeats.
	Tags(ev *event.Event) []string
}

// Options are the plug-ins. The zero value reads dates in UTC, shows codes as written and adds no tags.
type Options struct {
	// Location is the time zone of the events' dates; nil means UTC.
	Location *time.Location
	// Names maps actor codes to display names; nil shows the codes.
	Names map[string]string
	// Tagger adds tags to each event; nil adds none.
	Tagger Tagger
	// Codes says which words name actors; nil means event.DefaultCodes.
	Codes *event.Codes
	// Related, when not nil, rewrites the Related section of each body.
	Related func(string) string
}

// Entry is one dated event in the list.
type Entry struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Date        string   `json:"date"`
	Time        string   `json:"time,omitempty"`
	Channel     string   `json:"channel"`
	People      string   `json:"people,omitempty"`
	Actors      []string `json:"actors,omitempty"`
	Patterns    []string `json:"patterns,omitempty"`
	Description string   `json:"description,omitempty"`
	Path        string   `json:"path"`
	Draft       bool     `json:"draft"`
	Summary     string   `json:"summary,omitempty"`
	// Event is the parsed file, for library callers that need more than the list holds.
	Event *event.Event `json:"-"`
}

// List is the result of Collect.
type List struct {
	// Entries are the dated events, newest first.
	Entries []Entry
	// Undated are the paths, inside the events folder, of files with no date.
	Undated []string
	// Files are every parsed file that was not skipped, in walk order, with any problems.
	Files []*event.Event
}

const summaryLimit = 320

// Collect walks dir and returns its dated events newest first. It leaves out folders named archive, folders
// whose name starts with a dot, README.md and INDEX.md files, and files whose front block sets skip.
func Collect(dir string, opts Options) (List, error) {
	var list List
	parse := event.Options{Location: opts.Location, Codes: opts.Codes, Related: opts.Related}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return skipDir(path, dir, d.Name())
		}
		if !isEventFile(d.Name()) {
			return nil
		}
		ev, err := event.ParseFile(path, parse)
		if err != nil {
			return err
		}
		if ev.Front.Skip {
			return nil
		}
		rel := relPath(dir, path)
		list.Files = append(list.Files, ev)
		if ev.Date.IsZero() {
			list.Undated = append(list.Undated, rel)
			return nil
		}
		list.Entries = append(list.Entries, entryFor(ev, rel, opts))
		return nil
	})
	if err != nil {
		return List{}, timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.Collect", "walk the events folder").WithPath(dir)
	}
	SortNewestFirst(list.Entries)
	return list, nil
}

func skipDir(path, root, name string) error {
	if path == root {
		return nil
	}
	if name == "archive" || strings.HasPrefix(name, ".") {
		return filepath.SkipDir
	}
	return nil
}

func isEventFile(name string) bool {
	if !strings.HasSuffix(name, ".md") {
		return false
	}
	return name != "README.md" && name != "INDEX.md"
}

func relPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func entryFor(ev *event.Event, rel string, opts Options) Entry {
	codes := opts.Codes
	if codes == nil {
		codes = event.DefaultCodes()
	}
	id := ev.ID()
	title := strings.TrimSpace(ev.Title)
	if title == "" {
		title = strings.TrimSpace(ev.Front.Title)
	}
	if title == "" {
		title = id
	}
	people := codes.ExpandNames(strings.TrimSpace(ev.People), opts.Names)
	if people == "" {
		people = codes.ExpandNames(strings.TrimSpace(ev.Front.People), opts.Names)
	}
	patterns := ev.Patterns
	if opts.Tagger != nil {
		patterns = event.Unique(append(append([]string(nil), patterns...), opts.Tagger.Tags(ev)...))
	}
	e := Entry{
		ID:          id,
		Title:       codes.ExpandNames(title, opts.Names),
		Date:        eventdate.CalendarDay(opts.Location, ev.Date),
		Channel:     ev.Channel,
		People:      people,
		Actors:      ev.Actors,
		Patterns:    patterns,
		Description: strings.TrimSpace(ev.Description),
		Path:        rel,
		Draft:       ev.Front.Draft,
		Summary:     clip(ev.Body, summaryLimit),
		Event:       ev,
	}
	if eventdate.HasWallClock(opts.Location, ev.Date) {
		loc := opts.Location
		if loc == nil {
			loc = time.UTC
		}
		e.Time = ev.Date.In(loc).Format("15:04")
	}
	return e
}

// SortNewestFirst orders entries by date, then time, then id, each newest or highest first. An entry with a
// time comes before an untimed entry on the same day.
func SortNewestFirst(entries []Entry) {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Date != entries[j].Date {
			return entries[i].Date > entries[j].Date
		}
		if entries[i].Time != entries[j].Time {
			return entries[i].Time > entries[j].Time
		}
		return entries[i].ID > entries[j].ID
	})
}

// clip cuts s to at most limit characters, ending with "..." when it cut, without splitting a character.
func clip(s string, limit int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	runes := []rune(s)
	return string(runes[:limit-3]) + "..."
}
