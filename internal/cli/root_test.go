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

const sampleEvents = "../../testdata/samples/events"

func TestBuildThenCheck(t *testing.T) {
	out := t.TempDir()
	if code, _, errOut := run(t, "build", "--events", sampleEvents, "--out", out); code != exitOK {
		t.Fatalf("build exit %d: %s", code, errOut)
	}
	code, stdout, _ := run(t, "build", "--check", "--events", sampleEvents, "--out", out)
	if code != exitOK || !strings.Contains(stdout, "Up to date") {
		t.Fatalf("check exit %d: %s", code, stdout)
	}
	code, stdout, _ = run(t, "build", "--check", "--events", sampleEvents, "--out", out, "--actors", "../../testdata/samples/actors.yaml")
	if code != exitError || !strings.Contains(stdout, "Stale") {
		t.Fatalf("check with names should be stale, exit %d: %s", code, stdout)
	}
}

func TestBuildDryRunWritesNothing(t *testing.T) {
	out := t.TempDir() + "/out"
	code, stdout, _ := run(t, "build", "--dry-run", "--events", sampleEvents, "--out", out)
	if code != exitOK || !strings.Contains(stdout, "Would write") {
		t.Fatalf("exit %d: %s", code, stdout)
	}
}

func TestBuildNeedsItsFlags(t *testing.T) {
	for _, args := range [][]string{
		{"build", "--events", sampleEvents},
		{"build", "--out", t.TempDir()},
		{"build", "--check", "--dry-run", "--events", sampleEvents, "--out", t.TempDir()},
		{"validate"},
		{"build", "--nope"},
	} {
		if code, _, _ := run(t, args...); code != exitUsage {
			t.Errorf("%v: exit %d, want %d", args, code, exitUsage)
		}
	}
}

func TestValidateReportsProblems(t *testing.T) {
	code, stdout, _ := run(t, "validate", "--events", "../../testdata/invalid/events")
	if code != exitError || !strings.Contains(stdout, "no-date.md: no date") {
		t.Fatalf("exit %d: %s", code, stdout)
	}
	code, stdout, _ = run(t, "validate", "--events", sampleEvents)
	if code != exitOK || !strings.Contains(stdout, "All 5 event file(s)") {
		t.Fatalf("exit %d: %s", code, stdout)
	}
}

func TestBuildNamesUndatedFiles(t *testing.T) {
	code, _, errOut := run(t, "build", "--events", "../../testdata/invalid/events", "--out", t.TempDir())
	if code != exitOK || !strings.Contains(errOut, "Left out 2 file(s) with no date") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}
