package eventdate

import (
	"testing"
	"time"
)

func TestParseWeekday(t *testing.T) {
	dash := string(rune(0x2014))
	cases := map[string]time.Weekday{
		"Friday":                time.Friday,
		"fri":                   time.Friday,
		"Thurs":                 time.Thursday,
		"MONDAY.":               time.Monday,
		"Wed, screenshots":      time.Wednesday,
		"Tue " + dash + " call": time.Tuesday,
		" sun ":                 time.Sunday,
	}
	for in, want := range cases {
		got, ok := ParseWeekday(in)
		if !ok || got != want {
			t.Errorf("ParseWeekday(%q) = %v, %v; want %v", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "approx", "-Friday", "Fridays", "AEDT"} {
		if _, ok := ParseWeekday(in); ok {
			t.Errorf("ParseWeekday(%q) read a day", in)
		}
	}
}

func TestWeekdayMismatches(t *testing.T) {
	text := "Date: 2026-12-04 (Friday)\n" +
		"Sent 2026-12-04 (Thursday) and again 2026-12-04 (thursday), 2026-12-04 (Thursday)\n" +
		"Due 2026-02-30 (Monday), meeting 2026-12-07 (approx)\n" +
		"Holiday 2027-01-01 (Fri), filed 2027-01-01 (Sat)\n"
	got := WeekdayMismatches(text)
	want := []WeekdayMismatch{
		{Line: 2, Date: "2026-12-04", Written: "Thursday", Actual: time.Friday},
		{Line: 4, Date: "2027-01-01", Written: "Sat", Actual: time.Friday},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d mismatches %+v; want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("mismatch %d = %+v; want %+v", i, got[i], want[i])
		}
	}
}

func TestWeekdayMismatchesNone(t *testing.T) {
	if got := WeekdayMismatches("Date: 2026-11-30 (Monday)\nno dates here\n"); len(got) != 0 {
		t.Fatalf("got %+v; want none", got)
	}
}
