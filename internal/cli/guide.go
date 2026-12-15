package cli

import (
	"io"
	"text/template"
)

// guideTemplate is the agent operating guide printed on a bare invoke.
const guideTemplate = `timeline {{.Version}}
Builds a newest-first list and an ISO-week log from a folder of dated event files.

Role and boundaries
  Reads Markdown event files and writes data files only, never a page.
  Never changes the event files.

Documentation for agents
  AGENTS.md
  docs/format.md

Read-only
  version   Print the release version
  help      Print every command and flag

Full command list: timeline help
`

var guide = template.Must(template.New("guide").Parse(guideTemplate))

func writeGuide(w io.Writer) error {
	return guide.Execute(w, struct{ Version string }{Version: Version()})
}
