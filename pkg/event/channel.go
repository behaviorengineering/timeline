package event

import "strings"

// The channels NormalizeChannel and InferChannel return.
const (
	ChannelMeeting = "meeting"
	ChannelEmail   = "email"
	ChannelTeams   = "teams"
	ChannelSlack   = "slack"
	ChannelCall    = "call"
	ChannelWritten = "written"
	ChannelOther   = "other"
)

// Channels lists every channel.
var Channels = []string{ChannelMeeting, ChannelEmail, ChannelTeams, ChannelSlack, ChannelCall, ChannelWritten, ChannelOther}

// NormalizeChannel maps channel text to one of Channels by the words it holds, so "video call" gives "call".
func NormalizeChannel(ch string) string {
	ch = strings.ToLower(strings.TrimSpace(ch))
	switch {
	case strings.Contains(ch, "call"), strings.Contains(ch, "phone"), strings.Contains(ch, "video"):
		return ChannelCall
	case strings.Contains(ch, "email"), strings.Contains(ch, "e-mail"):
		return ChannelEmail
	case strings.Contains(ch, "teams"):
		return ChannelTeams
	case strings.Contains(ch, "slack"), strings.Contains(ch, "whatsapp"):
		return ChannelSlack
	case strings.Contains(ch, "meeting"):
		return ChannelMeeting
	case strings.Contains(ch, "written"):
		return ChannelWritten
	default:
		return ChannelOther
	}
}

// InferChannel guesses a channel from words in an event's Markdown when the file names none.
func InferChannel(md string) string {
	lower := strings.ToLower(md)
	switch {
	case strings.Contains(lower, "phone call"), strings.Contains(lower, "video call"), strings.Contains(lower, "call"):
		return ChannelCall
	case strings.Contains(lower, "email"), strings.Contains(lower, "e-mail"):
		return ChannelEmail
	case strings.Contains(lower, "microsoft teams"), strings.Contains(lower, "teams chat"), strings.HasPrefix(lower, "teams "):
		return ChannelTeams
	case strings.Contains(lower, "slack"):
		return ChannelSlack
	case strings.Contains(lower, "whatsapp"):
		return ChannelSlack
	case strings.Contains(lower, "meeting"):
		return ChannelMeeting
	default:
		return ChannelOther
	}
}
