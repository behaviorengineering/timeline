package eventdate

import (
	"testing"
	"time"
)

func TestParseFromMarkdown(t *testing.T) {
	loc := sydney(t)
	cases := []struct {
		name, raw, want string
	}{
		{
			"email evidence",
			"# Email\n\nDate: **2026-06-05**\nTime: **4:11 PM** (Friday)\nFrom: someone@example.com\n",
			"2026-06-05T16:11:00+10:00",
		},
		{
			"date sent with time",
			"Date sent: 2026-06-05, 5:54 PM (Friday)\nFrom: someone@example.com\n",
			"2026-06-05T17:54:00+10:00",
		},
		{
			"call date with approximate time",
			"**Call date:** **2026-06-05 (Friday) ~1:00 PM**\nPeople: A, B\n",
			"2026-06-05T13:00:00+10:00",
		},
		{
			"call date without tilde",
			"**Call date:** **2026-06-05 (Friday) 1:15 PM**\nPeople: A, B\n",
			"2026-06-05T13:15:00+10:00",
		},
		{
			"mail header on the date line",
			"Date: **2026-06-05 (Friday) late night** " + emDash + " mail headers **Sat 2026-06-06 00:09**\nTime: **00:09** (per sent-mail headers)\n",
			"2026-06-06T00:09:00+10:00",
		},
		{
			"meeting time range",
			"Date: 2026-06-24 (Wednesday)\nTime: **11:00 AM " + enDash + " 11:25 AM** (Teams)\n",
			"2026-06-24T11:00:00+10:00",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tm, ok := ParseFromMarkdown(loc, []byte(tc.raw))
			if !ok {
				t.Fatal("expected parse ok")
			}
			if got := tm.Format(time.RFC3339); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestParseFromMarkdownNeedsATime(t *testing.T) {
	loc := sydney(t)
	for _, raw := range []string{
		"Date: 2026-06-24\n",
		"Time: 9:00 AM\nDate: 2026-06-24\n",
		"No dates here.\n",
	} {
		if tm, ok := ParseFromMarkdown(loc, []byte(raw)); ok {
			t.Errorf("%q gave %s, want no result", raw, tm)
		}
	}
}
