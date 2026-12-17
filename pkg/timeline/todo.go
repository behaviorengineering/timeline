package timeline

import (
	"os"
	"regexp"
	"strings"
)

// todoMark finds the comment that marks a file's problems as a known todo, such as
// <!-- timeline-validate: todo, the date is in the scanned original -->.
var todoMark = regexp.MustCompile(`<!--\s*timeline-validate:\s*todo\b[\s,:-]*(.*?)\s*-->`)

// knownTodo returns the reason a file's problems are a known todo, and whether the file carries the mark.
// A mark with no reason does not count, so a todo cannot be set without saying why.
func knownTodo(path string) (reason string, marked bool) {
	raw, err := os.ReadFile(path) //nolint:gosec // The path comes from the events folder walk.
	if err != nil {
		return "", false
	}
	m := todoMark.FindSubmatch(raw)
	if m == nil {
		return "", false
	}
	reason = strings.TrimSpace(string(m[1]))
	return reason, reason != ""
}
