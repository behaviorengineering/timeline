package event

import "strings"

const relatedHeading = "Related"

// bodySections are the sections after "What happened" that the body keeps, each with the spellings it accepts.
var bodySections = []struct {
	heading string
	aliases []string
}{
	{heading: "Exact words", aliases: []string{"Exact words", "Exact Words"}},
	{heading: "Why it matters", aliases: []string{"Why it matters", "Why It Matters"}},
	{heading: relatedHeading, aliases: []string{relatedHeading}},
}

// BuildBody assembles an event's body from its Markdown: the "What happened" section first with no heading,
// then "Exact words", "Why it matters" and "Related" with their headings. Related, when not nil, rewrites the
// Related section, such as to turn file paths into links.
func BuildBody(md string, related func(string) string) string {
	what := Section(md, "What happened")
	if what == "" {
		what = Section(md, "What Happened")
	}

	var parts []string
	if what != "" {
		parts = append(parts, what)
	}
	for _, sec := range bodySections {
		body := ""
		for _, alias := range sec.aliases {
			body = Section(md, alias)
			if body != "" {
				break
			}
		}
		if body == "" {
			continue
		}
		if sec.heading == relatedHeading && related != nil {
			body = related(body)
		}
		parts = append(parts, "## "+sec.heading+"\n\n"+body)
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

// Section returns the text under a "## heading" line up to the next "## " heading, trimmed. The heading match
// ignores case and anything after the heading on its line, so "## Exact words (Ana)" counts as "Exact words".
func Section(md, heading string) string {
	marker := "## " + heading
	idx := strings.Index(strings.ToLower(md), strings.ToLower(marker))
	if idx < 0 {
		return ""
	}
	rest := md[idx+len(marker):]
	j := strings.IndexByte(rest, '\n')
	if j < 0 {
		return ""
	}
	rest = rest[j+1:]
	rest = strings.TrimLeft(rest, " \t\r\n")
	if j := strings.Index(rest, "\n## "); j >= 0 {
		rest = rest[:j]
	}
	return strings.TrimSpace(rest)
}
