package event

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/behaviorengineering/timeline/pkg/eventdate"
)

// Problems the date checks report.
const (
	ProblemWeekday  = "a date and its weekday disagree"
	ProblemFileDate = "the date in the file name is not in the header"
)

var (
	isoDateRe       = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	dateRangeRe     = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})\s*(?:[\x{2013}\x{2014}-]|to)\s*(\d{4}-\d{2}-\d{2})`)
	fileDateNoteRe  = regexp.MustCompile(`(?i)(file\s*name|filename\s*uses|filename:)`)
	correctedDateRe = regexp.MustCompile(`(?i)corrected date`)
)

// checkDates adds the date consistency problems for the whole text of the file.
func (ev *Event) checkDates(text string) {
	for _, m := range eventdate.WeekdayMismatches(text) {
		ev.Problems = append(ev.Problems,
			fmt.Sprintf("%s: line %d: %s (%s) is a %s", ProblemWeekday, m.Line, m.Date, m.Written, m.Actual))
	}
	if msg, ok := fileDateProblem(ev.Filename, text); ok {
		ev.Problems = append(ev.Problems, msg)
	}
}

// fileDateProblem reports a file whose name starts with a date that its header does not support. The header
// is the text before "## What happened". The header supports the date when it names it, names a range that
// holds it, says the date was corrected, or carries a note about the file name. A header that names no date
// at all is fine, because the event then takes its date from the file name.
func fileDateProblem(filename, text string) (string, bool) {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	if len(base) < 11 || base[10] != '-' || !isoDateRe.MatchString(base[:10]) {
		return "", false
	}
	fileDate := base[:10]
	header := headerOf(text)
	dates := isoDateRe.FindAllString(header, -1)
	if len(dates) == 0 || correctedDateRe.MatchString(header) || fileDateNoteRe.MatchString(header) {
		return "", false
	}
	for _, d := range dates {
		if d == fileDate {
			return "", false
		}
	}
	if inRange(header, fileDate) {
		return "", false
	}
	return fmt.Sprintf("%s: the file name says %s, the header names %s; add it to the Date: line or a range, "+
		"or say why in a note about the file name", ProblemFileDate, fileDate, strings.Join(Unique(dates), ", ")), true
}

func headerOf(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "## What happened") {
			return strings.Join(lines[:i], "\n")
		}
	}
	return text
}

func inRange(header, date string) bool {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return false
	}
	for _, m := range dateRangeRe.FindAllStringSubmatch(header, -1) {
		start, err1 := time.Parse(time.DateOnly, m[1])
		end, err2 := time.Parse(time.DateOnly, m[2])
		if err1 == nil && err2 == nil && !t.Before(start) && !t.After(end) {
			return true
		}
	}
	return false
}
