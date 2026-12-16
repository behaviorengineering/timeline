package eventdate

import (
	"regexp"
	"strings"
	"time"
)

// WeekdayMismatch is a date written with a weekday the calendar does not give it, such as
// "2026-12-04 (Thursday)" when 4 December 2026 is a Friday.
type WeekdayMismatch struct {
	// Line is the 1-based line of text the pair is on.
	Line int
	// Date is the date as written, YYYY-MM-DD.
	Date string
	// Written is the weekday text inside the brackets, as written.
	Written string
	// Actual is the weekday the calendar gives the date.
	Actual time.Weekday
}

var dateWeekdayRe = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})\s*\(([^)]+)\)`)

// noteSeparators end the day name when a note follows it in the brackets, as in "(Wed, screenshots)".
var noteSeparators = ",-;" + string(rune(0x2014))

var weekdayNames = map[string]time.Weekday{
	"monday": time.Monday, "mon": time.Monday,
	"tuesday": time.Tuesday, "tue": time.Tuesday, "tues": time.Tuesday,
	"wednesday": time.Wednesday, "wed": time.Wednesday,
	"thursday": time.Thursday, "thu": time.Thursday, "thur": time.Thursday, "thurs": time.Thursday,
	"friday": time.Friday, "fri": time.Friday,
	"saturday": time.Saturday, "sat": time.Saturday,
	"sunday": time.Sunday, "sun": time.Sunday,
}

// ParseWeekday reads an English day name or its short form, in any case, with an optional trailing full
// stop. A note after a comma, hyphen, semicolon or dash is ignored, so "Wed, screenshots" reads as Wednesday.
func ParseWeekday(s string) (time.Weekday, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, noteSeparators); i > 0 {
		s = strings.TrimSpace(s[:i])
	}
	w, ok := weekdayNames[strings.TrimSuffix(s, ".")]
	return w, ok
}

// WeekdayMismatches finds every "YYYY-MM-DD (Weekday)" pair in text whose weekday is wrong. A pair whose
// date is not a real day, or whose brackets do not start with a day name, is not reported. A pair repeated on
// the same line is reported once.
func WeekdayMismatches(text string) []WeekdayMismatch {
	var out []WeekdayMismatch
	for i, line := range strings.Split(text, "\n") {
		seen := map[string]bool{}
		for _, m := range dateWeekdayRe.FindAllStringSubmatch(line, -1) {
			date, written := m[1], strings.TrimSpace(m[2])
			key := date + "|" + strings.ToLower(written)
			if seen[key] {
				continue
			}
			seen[key] = true
			if mm, ok := checkWeekday(i+1, date, written); ok {
				out = append(out, mm)
			}
		}
	}
	return out
}

func checkWeekday(line int, date, written string) (WeekdayMismatch, bool) {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return WeekdayMismatch{}, false
	}
	claimed, ok := ParseWeekday(written)
	if !ok || claimed == t.Weekday() {
		return WeekdayMismatch{}, false
	}
	return WeekdayMismatch{Line: line, Date: date, Written: written, Actual: t.Weekday()}, true
}
