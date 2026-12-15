// Package eventdate reads calendar dates and wall-clock times from event text in one time zone.
//
// Every function takes the zone as a *time.Location, and a nil zone means UTC. A date with
// no clock is midnight on that day in the zone.
package eventdate

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/behaviorengineering/timeline/pkg/timelineerr"
)

const dayLayout = "2006-01-02"

func zone(loc *time.Location) *time.Location {
	if loc == nil {
		return time.UTC
	}
	return loc
}

// ParseCalendarDate parses a YYYY-MM-DD day as midnight in loc.
func ParseCalendarDate(loc *time.Location, dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)
	t, err := time.ParseInLocation(dayLayout, dateStr, zone(loc))
	if err != nil {
		return time.Time{}, timelineerr.Wrap(err, timelineerr.CodeInvalid, "eventdate.ParseCalendarDate",
			fmt.Sprintf("parse calendar date %q", dateStr))
	}
	return t, nil
}

// CalendarDay returns the YYYY-MM-DD day of instant t in loc.
func CalendarDay(loc *time.Location, t time.Time) string {
	return t.In(zone(loc)).Format(dayLayout)
}

// HasWallClock reports whether t is not midnight on its day in loc.
func HasWallClock(loc *time.Location, t time.Time) bool {
	if t.IsZero() {
		return false
	}
	w := t.In(zone(loc))
	return w.Hour() != 0 || w.Minute() != 0 || w.Second() != 0
}

// FormatRFC3339 formats an instant with its own zone offset.
func FormatRFC3339(t time.Time) string {
	return t.Format(time.RFC3339)
}

// ZoneOffsetAt returns the UTC offset of loc at instant t, such as "+10:00".
func ZoneOffsetAt(loc *time.Location, t time.Time) string {
	_, offset := t.In(zone(loc)).Zone()
	return formatOffsetSeconds(offset)
}

// ParseClockText parses a wall-clock fragment such as "1:15 PM", "00:09" or "11:00 AM - 11:25 AM".
// A range gives its start.
func ParseClockText(clockRaw string) (time.Time, bool) {
	t := extractClock(clockRaw)
	return t, !t.IsZero()
}

var mailHeaderDateTimeRe = regexp.MustCompile(`(?i)\bheaders?\b[^0-9]*(?:[A-Za-z]{3}\s+)?(\d{4}-\d{2}-\d{2})\s+(\d{1,2}:\d{2})`)

// ParseMailHeaderDateTime reads a mail-header date and time from a line, such as
// "mail headers **Sat 2026-06-06 00:09**", as a wall-clock time in loc.
func ParseMailHeaderDateTime(loc *time.Location, line string) (time.Time, bool) {
	m := mailHeaderDateTimeRe.FindStringSubmatch(line)
	if len(m) < 3 {
		return time.Time{}, false
	}
	return CombineDateClock(loc, m[1], m[2])
}

// CombineDateClock joins a YYYY-MM-DD day and wall-clock text into one instant in loc.
func CombineDateClock(loc *time.Location, dateStr, clockRaw string) (time.Time, bool) {
	loc = zone(loc)
	day, err := ParseCalendarDate(loc, dateStr)
	if err != nil {
		return time.Time{}, false
	}
	clock := extractClock(clockRaw)
	if clock.IsZero() {
		return time.Time{}, false
	}
	return time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, loc), true
}

// rangeSeparators split a time range; the em dash and en dash are written as escapes.
var rangeSeparators = []string{" \u2013 ", " - ", "\u2014", "\u2013", "-"}

var clockLayouts = []string{
	"3:04 PM", "3:04PM", "15:04", "3 PM", "3PM",
	"3:04 AM", "3:04AM", "3 AM", "3AM",
}

func extractClock(s string) time.Time {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "*", "")
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "~")
	if i := strings.Index(s, "("); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	s = rangeStart(s)
	s = dropTrailingWords(s)
	for _, f := range clockLayouts {
		if t, err := time.Parse(f, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// rangeStart keeps the start of "11:00 AM - 11:25 AM" or "3:41-3:48 PM", taking a meridiem from the end.
func rangeStart(s string) string {
	for _, sep := range rangeSeparators {
		if i := strings.Index(s, sep); i >= 0 {
			head := strings.TrimSpace(s[:i])
			tail := strings.TrimSpace(s[i+len(sep):])
			return applyMeridiemFromTail(head, tail)
		}
	}
	return s
}

// dropTrailingWords turns "11:00 start" into "11:00" and keeps "11:00 AM" whole.
func dropTrailingWords(s string) string {
	i := strings.Index(s, " ")
	if i < 0 {
		return s
	}
	head := strings.TrimSpace(s[:i])
	tail := strings.TrimSpace(s[i+1:])
	tailUpper := strings.ToUpper(tail)
	if strings.HasSuffix(tailUpper, "AM") || strings.HasSuffix(tailUpper, "PM") {
		return head + " " + tail
	}
	if looksLikeClock(head) && !looksLikeClock(tail) {
		return head
	}
	return s
}

func applyMeridiemFromTail(head, tail string) string {
	head = strings.TrimSpace(head)
	if hasMeridiem(head) {
		return head
	}
	if mer := meridiemSuffix(tail); mer != "" {
		return strings.TrimSpace(head + mer)
	}
	return head
}

func hasMeridiem(s string) bool {
	u := strings.ToUpper(strings.TrimSpace(s))
	return strings.HasSuffix(u, "AM") || strings.HasSuffix(u, "PM")
}

func meridiemSuffix(s string) string {
	u := strings.ToUpper(strings.TrimSpace(s))
	switch {
	case strings.HasSuffix(u, "AM"):
		return " AM"
	case strings.HasSuffix(u, "PM"):
		return " PM"
	default:
		return ""
	}
}

func looksLikeClock(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, f := range []string{"3:04 PM", "3:04PM", "15:04", "3 PM", "3PM", "3:04 AM", "3:04AM"} {
		if _, err := time.Parse(f, s); err == nil {
			return true
		}
	}
	return false
}

func formatOffsetSeconds(sec int) string {
	sign := "+"
	if sec < 0 {
		sign = "-"
		sec = -sec
	}
	return fmt.Sprintf("%s%02d:%02d", sign, sec/3600, (sec%3600)/60)
}
