package eventdate

import (
	"testing"
	"time"

	"github.com/behaviorengineering/timeline/pkg/timelineerr"
)

// Dash characters built from code points, so the source holds no dash glyphs.
const (
	emDash = string(rune(0x2014))
	enDash = string(rune(0x2013))
)

func sydney(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestParseMailHeaderDateTime(t *testing.T) {
	loc := sydney(t)
	line := `Date: **2026-06-05 (Friday) late night** ` + emDash + ` mail headers **Sat 2026-06-06 00:09**`
	tm, ok := ParseMailHeaderDateTime(loc, line)
	if !ok {
		t.Fatal("expected ok")
	}
	if got := FormatRFC3339(tm); got != "2026-06-06T00:09:00+10:00" {
		t.Fatalf("got %s", got)
	}
}

func TestCombineDateClock(t *testing.T) {
	loc := sydney(t)
	cases := []struct {
		name, day, clock, want string
	}{
		{"range with PM on the end", "2026-06-05", "3:41" + enDash + "3:48 PM", "2026-06-05T15:41:00+10:00"},
		{"winter AEST", "2026-06-25", "11:00 AM", "2026-06-25T11:00:00+10:00"},
		{"summer AEDT", "2026-01-15", "11:00 AM", "2026-01-15T11:00:00+11:00"},
		{"spaced en dash range", "2026-06-24", "11:00 AM " + enDash + " 11:25 AM", "2026-06-24T11:00:00+10:00"},
		{"em dash range", "2026-06-24", "11:00" + emDash + "11:25 AM", "2026-06-24T11:00:00+10:00"},
		{"approximate start with a word after", "2026-06-25", "~11:00 AM start", "2026-06-25T11:00:00+10:00"},
		{"24-hour clock", "2026-06-25", "14:30", "2026-06-25T14:30:00+10:00"},
		{"bare hour", "2026-06-25", "2PM", "2026-06-25T14:00:00+10:00"},
		{"bold and a note in brackets", "2026-06-25", "**9:15 AM** (start)", "2026-06-25T09:15:00+10:00"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tm, ok := CombineDateClock(loc, tc.day, tc.clock)
			if !ok {
				t.Fatal("expected ok")
			}
			if got := FormatRFC3339(tm); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestCombineDateClockRejectsBadInput(t *testing.T) {
	loc := sydney(t)
	if _, ok := CombineDateClock(loc, "2026-02-30", "9:00 AM"); ok {
		t.Error("an impossible day should fail")
	}
	if _, ok := CombineDateClock(loc, "2026-06-25", "after lunch"); ok {
		t.Error("text with no clock should fail")
	}
}

func TestCombineDateClockKeepsTheDayAtLateNight(t *testing.T) {
	loc := sydney(t)
	tm, ok := CombineDateClock(loc, "2026-06-25", "11:30 PM")
	if !ok {
		t.Fatal("expected ok")
	}
	if CalendarDay(loc, tm) != "2026-06-25" {
		t.Fatalf("day %s", CalendarDay(loc, tm))
	}
	if utc := tm.UTC(); utc.Day() != 25 || utc.Hour() != 13 {
		t.Fatalf("utc %s", FormatRFC3339(utc))
	}
}

func TestZoneOffsetFollowsDaylightSaving(t *testing.T) {
	loc, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	winter, _ := CombineDateClock(loc, "2026-01-15", "3:00 PM")
	summer, _ := CombineDateClock(loc, "2026-06-15", "3:00 PM")
	if got := ZoneOffsetAt(loc, winter); got != "+00:00" {
		t.Errorf("winter offset %s", got)
	}
	if got := ZoneOffsetAt(loc, summer); got != "+01:00" {
		t.Errorf("summer offset %s", got)
	}
}

func TestHasWallClock(t *testing.T) {
	loc := sydney(t)
	mid, err := ParseCalendarDate(loc, "2026-06-25")
	if err != nil {
		t.Fatal(err)
	}
	clock, _ := CombineDateClock(loc, "2026-06-25", "9:00 AM")
	if HasWallClock(loc, mid) {
		t.Error("midnight should not have a wall clock")
	}
	if !HasWallClock(loc, clock) {
		t.Error("9am should have a wall clock")
	}
	if HasWallClock(loc, time.Time{}) {
		t.Error("the zero time should not have a wall clock")
	}
}

func TestParseCalendarDateErrorIsInvalid(t *testing.T) {
	_, err := ParseCalendarDate(nil, "2026-13-01")
	if !timelineerr.Is(err, timelineerr.CodeInvalid) {
		t.Fatalf("want an invalid error, got %v", err)
	}
}

func TestNilZoneIsUTC(t *testing.T) {
	tm, ok := CombineDateClock(nil, "2026-06-25", "9:00 AM")
	if !ok || FormatRFC3339(tm) != "2026-06-25T09:00:00Z" {
		t.Fatalf("got %s %v", FormatRFC3339(tm), ok)
	}
	if got := ZoneOffsetAt(nil, tm); got != "+00:00" {
		t.Fatalf("offset %s", got)
	}
}
