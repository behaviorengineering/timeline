package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestBareInvokePrintsGuide(t *testing.T) {
	code, out, _ := run(t)
	if code != exitOK {
		t.Fatalf("exit %d, want %d", code, exitOK)
	}
	for _, want := range []string{"timeline ", "Role and boundaries", "Documentation for agents", "AGENTS.md", "timeline help"} {
		if !strings.Contains(out, want) {
			t.Errorf("guide lacks %q:\n%s", want, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines < 10 {
		t.Errorf("guide has %d lines, want at least 10", lines)
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != exitOK || !strings.HasPrefix(out, "timeline ") {
		t.Fatalf("exit %d, output %q", code, out)
	}
}

func TestUnknownCommandExitsWithUsage(t *testing.T) {
	code, _, errOut := run(t, "not-a-command")
	if code != exitUsage {
		t.Fatalf("exit %d, want %d", code, exitUsage)
	}
	if !strings.Contains(errOut, "timeline help") {
		t.Errorf("stderr lacks the help pointer: %q", errOut)
	}
}

func TestHelpListsCommands(t *testing.T) {
	code, out, _ := run(t, "help")
	if code != exitOK || !strings.Contains(out, "version") {
		t.Fatalf("exit %d, output %q", code, out)
	}
}
