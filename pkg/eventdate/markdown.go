package eventdate

import (
	"regexp"
	"strings"
	"time"
)

var (
	dateLineRe         = regexp.MustCompile(`(?i)^(?:\*\*)?(?:date)(?:\s+sent)?(?:\*\*)?:\s*(.+)$`)
	dateInTextRe       = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})`)
	dateSentCombinedRe = regexp.MustCompile(`(?i)^(?:\*\*)?date\s+sent(?:\*\*)?:\s*\*{0,2}(\d{4}-\d{2}-\d{2})\s*,\s*\*{0,2}([^(\n]+)`)
	timeLineRe         = regexp.MustCompile(`(?i)^(?:\*\*)?time(?:\*\*)?:\s*(.+)$`)
	callDateLineRe     = regexp.MustCompile(`(?i)^.*call\s+date.*$`)
)

// ParseFromMarkdown returns the first date and time it finds in Markdown text, read in loc.
//
// It reads, line by line: a mail-header date and time; a "Date sent: day, time" line; a
// "Call date:" line with a day and an optional time; a "Date:" line; and a "Time:" line that
// follows a day. It returns at the first line that gives both a day and a time, and false
// when no line gives a time.
func ParseFromMarkdown(loc *time.Location, raw []byte) (time.Time, bool) {
	var day time.Time
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if t, ok, matched := readLine(loc, line, &day); matched {
			if ok {
				return t, true
			}
			continue
		}
	}
	return time.Time{}, false
}

// readLine reads one line and reports, in matched, whether the line was one of the date or
// time forms, and in ok whether it gave a full instant. A line that gives only a day stores it in day.
func readLine(loc *time.Location, line string, day *time.Time) (t time.Time, ok, matched bool) {
	if ht, ok := ParseMailHeaderDateTime(loc, line); ok {
		return ht, true, true
	}
	if m := dateSentCombinedRe.FindStringSubmatch(line); len(m) > 2 {
		t, ok := CombineDateClock(loc, strings.TrimSpace(m[1]), strings.TrimSpace(m[2]))
		return t, ok, true
	}
	if callDateLineRe.MatchString(line) {
		t, ok := readCallDate(loc, line, day)
		return t, ok, true
	}
	if m := dateLineRe.FindStringSubmatch(line); len(m) > 1 {
		storeDay(loc, firstDateInText(m[1]), day)
		return time.Time{}, false, true
	}
	if m := timeLineRe.FindStringSubmatch(line); len(m) > 1 {
		if day.IsZero() {
			return time.Time{}, false, true
		}
		t, ok := CombineDateClock(loc, CalendarDay(loc, *day), strings.TrimSpace(m[1]))
		return t, ok, true
	}
	return time.Time{}, false, false
}

func readCallDate(loc *time.Location, line string, day *time.Time) (time.Time, bool) {
	d := firstDateInText(line)
	if d == "" {
		return time.Time{}, false
	}
	if clock := extractClockFromLine(line); clock != "" {
		if t, ok := CombineDateClock(loc, d, clock); ok {
			return t, true
		}
	}
	storeDay(loc, d, day)
	return time.Time{}, false
}

func storeDay(loc *time.Location, d string, day *time.Time) {
	if d == "" {
		return
	}
	if parsed, err := ParseCalendarDate(loc, d); err == nil {
		*day = parsed
	}
}

func extractClockFromLine(line string) string {
	if idx := strings.Index(line, "~"); idx >= 0 {
		if _, ok := ParseClockText(line[idx+1:]); ok {
			return strings.TrimSpace(line[idx+1:])
		}
	}
	if i := strings.LastIndex(line, ")"); i >= 0 {
		tail := strings.TrimSpace(strings.Trim(line[i+1:], "* "))
		if _, ok := ParseClockText(tail); ok {
			return tail
		}
	}
	if _, ok := ParseClockText(line); ok {
		return line
	}
	return ""
}

func firstDateInText(s string) string {
	m := dateInTextRe.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}
