package event

import (
	"regexp"
	"strings"

	"github.com/behaviorengineering/timeline/pkg/timelineerr"
)

// DefaultCodePattern matches an upper-case word that may hold digits and hyphens, such as ANA or TEAM-LEAD.
const DefaultCodePattern = `[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*`

// Codes tells the parser which words name actors. A host with its own code scheme builds one with NewCodes.
type Codes struct {
	pattern  *regexp.Regexp
	whole    *regexp.Regexp
	inParens *regexp.Regexp
	suffix   *regexp.Regexp
	fromPart func(part string) string
}

// NewCodes builds the rules from a pattern that matches one code, written without anchors or a capture group.
// FromPart, when not nil, decides which code a comma-separated part of the People line names, and returns ""
// for a part that names none; when nil, a part names the code in brackets after a name, or is itself a code.
func NewCodes(pattern string, fromPart func(part string) string) (*Codes, error) {
	group := "(?:" + pattern + ")"
	p, err := regexp.Compile(group)
	if err != nil {
		return nil, timelineerr.Wrap(err, timelineerr.CodeInvalid, "event.NewCodes", "compile the code pattern")
	}
	c := &Codes{
		pattern:  p,
		whole:    regexp.MustCompile(`^` + group + `$`),
		inParens: regexp.MustCompile(`\((` + group + `)\)`),
		suffix:   regexp.MustCompile(`\s+\(` + group + `\)`),
		fromPart: fromPart,
	}
	if c.fromPart == nil {
		c.fromPart = c.defaultFromPart
	}
	return c, nil
}

var defaultCodes = func() *Codes {
	c, err := NewCodes(DefaultCodePattern, nil)
	if err != nil {
		panic(err)
	}
	return c
}()

// DefaultCodes returns the rules for DefaultCodePattern.
func DefaultCodes() *Codes { return defaultCodes }

func (c *Codes) defaultFromPart(part string) string {
	if m := c.inParens.FindStringSubmatch(part); len(m) > 1 {
		return m[1]
	}
	if c.whole.MatchString(part) {
		return part
	}
	return ""
}

// Pattern returns the expression that matches one code.
func (c *Codes) Pattern() *regexp.Regexp { return c.pattern }

// FromPeople returns the codes on a People line, in order with repeats removed.
func (c *Codes) FromPeople(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if code := c.fromPart(part); code != "" {
			out = append(out, code)
		}
	}
	return Unique(out)
}

// fromActorsSection reads codes from the lines of a "## Actors" section.
func (c *Codes) fromActorsSection(md string) []string {
	section := Section(md, "Actors")
	if section == "" {
		return nil
	}
	var out []string
	for _, line := range strings.Split(section, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "-")
		line = strings.TrimPrefix(line, "*")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, c.FromPeople(line)...)
	}
	return Unique(out)
}
