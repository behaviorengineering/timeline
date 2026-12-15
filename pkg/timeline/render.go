package timeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"
	"time"

	"github.com/behaviorengineering/timeline/pkg/event"
	"github.com/behaviorengineering/timeline/pkg/timelineerr"
)

// Output paths inside the output folder.
const (
	ListJSONPath = "timeline.json"
	ListMDPath   = "timeline.md"
	WeeksDir     = "weeks"
	IndexPath    = WeeksDir + "/INDEX.md"
)

// File is one output file: its path inside the output folder, with forward slashes, and its bytes.
type File struct {
	Path string
	Data []byte
}

const listVersion = 1

type listJSON struct {
	Version int     `json:"version"`
	Updated string  `json:"updated"`
	Count   int     `json:"count"`
	Events  []Entry `json:"events"`
}

// row is one table row, ready to print.
type row struct {
	Date, Time, Title, Channel, Actors, Path string
}

type week struct {
	Week    string
	Updated string
	File    string
	Count   int
	Rows    []row
}

const tableTemplate = `{{define "table"}}| date | time | title | channel | actors | path |
| --- | --- | --- | --- | --- | --- |
{{range .}}| {{.Date}} | {{.Time}} | {{.Title}} | {{.Channel}} | {{.Actors}} | {{.Path}} |
{{end}}{{end}}`

const listTemplate = `---
updated: {{.Updated}}
count: {{.Count}}
---

# Timeline

{{template "table" .Rows}}`

const weekTemplate = `---
week: {{.Week}}
updated: {{.Updated}}
---

# Week {{.Week}}

{{template "table" .Rows}}`

const indexTemplate = `---
updated: {{.Updated}}
---

# Weeks

| week | events | file |
| --- | --- | --- |
{{range .Weeks}}| {{.Week}} | {{.Count}} | [{{.File}}]({{.File}}) |
{{end}}`

var (
	listTmpl  = template.Must(template.Must(template.New("list").Parse(tableTemplate)).Parse(listTemplate))
	weekTmpl  = template.Must(template.Must(template.New("week").Parse(tableTemplate)).Parse(weekTemplate))
	indexTmpl = template.Must(template.New("index").Parse(indexTemplate))
)

// Render returns the output files for list, in a fixed order: the JSON list, the Markdown list, the week index
// and then the week files, newest week first. Names gives the display names for the actors column.
func Render(list List, names map[string]string) ([]File, error) {
	entries := list.Entries
	if entries == nil {
		entries = []Entry{}
	}
	updated := ""
	if len(entries) > 0 {
		updated = entries[0].Date
	}
	rows := make([]row, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, rowFor(e, names))
	}
	weeks, err := groupWeeks(entries, rows)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(listJSON{Version: listVersion, Updated: updated, Count: len(entries), Events: entries}); err != nil {
		return nil, timelineerr.Wrap(err, timelineerr.CodeInvalid, "timeline.Render", "encode "+ListJSONPath)
	}
	files := []File{{Path: ListJSONPath, Data: append([]byte(nil), buf.Bytes()...)}}

	md, err := execute(listTmpl, ListMDPath, struct {
		Updated string
		Count   int
		Rows    []row
	}{updated, len(entries), rows})
	if err != nil {
		return nil, err
	}
	files = append(files, md)

	index, err := execute(indexTmpl, IndexPath, struct {
		Updated string
		Weeks   []week
	}{updated, weeks})
	if err != nil {
		return nil, err
	}
	files = append(files, index)

	for _, w := range weeks {
		f, err := execute(weekTmpl, WeeksDir+"/"+w.File, w)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

func execute(t *template.Template, path string, data any) (File, error) {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return File{}, timelineerr.Wrap(err, timelineerr.CodeInvalid, "timeline.Render", "render "+path)
	}
	return File{Path: path, Data: buf.Bytes()}, nil
}

func rowFor(e Entry, names map[string]string) row {
	return row{
		Date:    cell(e.Date),
		Time:    cell(e.Time),
		Title:   cell(e.Title),
		Channel: cell(e.Channel),
		Actors:  cell(strings.Join(event.DisplayNames(e.Actors, names), ", ")),
		Path:    cell(e.Path),
	}
}

// cell makes a value safe inside a table row: a pipe is escaped and line breaks become spaces.
func cell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "|", `\|`)
}

// WeekOf returns the ISO week of a YYYY-MM-DD day, such as "2026-W53" for 2027-01-01.
func WeekOf(day string) (string, error) {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return "", timelineerr.Wrap(err, timelineerr.CodeInvalid, "timeline.WeekOf", "parse day "+day)
	}
	y, w := t.ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w), nil
}

// groupWeeks splits the newest-first entries into weeks, newest week first. Entries arrive sorted, so each
// week's rows stay newest first and the first row of a week gives its updated day.
func groupWeeks(entries []Entry, rows []row) ([]week, error) {
	var weeks []week
	byName := map[string]int{}
	for i, e := range entries {
		name, err := WeekOf(e.Date)
		if err != nil {
			return nil, err
		}
		idx, ok := byName[name]
		if !ok {
			idx = len(weeks)
			byName[name] = idx
			weeks = append(weeks, week{Week: name, Updated: e.Date, File: name + ".md"})
		}
		weeks[idx].Rows = append(weeks[idx].Rows, rows[i])
		weeks[idx].Count++
	}
	return weeks, nil
}
