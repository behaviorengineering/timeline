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
  validate --events DIR             Report files that break the format
  build --check --events DIR --out DIR
                                    Exit 1 when the outputs on disk are stale
  build --dry-run --events DIR --out DIR
                                    List the files a build would change
  version                           Print the release version
  help                              Print every command and flag

Writes files
  build --events DIR --out DIR      Write the list, week files and index into --out

Automation rules
  build writes only inside --out and never changes the event files.
  The same events, --zone and --actors always give the same bytes.
  No command prompts, so every command runs headless.

Full command list: timeline help
`

var guide = template.Must(template.New("guide").Parse(guideTemplate))

func writeGuide(w io.Writer) error {
	return guide.Execute(w, struct{ Version string }{Version: Version()})
}
