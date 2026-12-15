package timelineerr

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"
)

func TestErrorFormatsItsParts(t *testing.T) {
	err := Wrap(fs.ErrNotExist, CodeIO, "event.Parse", "read file").WithPath("a.md")
	if got, want := err.Error(), "event.Parse: a.md: read file: file does not exist"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := New(CodeInvalid, "op", "no date").Error(), "op: no date"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestIsFindsTheCodeInTheChain(t *testing.T) {
	inner := New(CodeInvalid, "eventdate.Parse", "bad day")
	outer := fmt.Errorf("context: %w", Wrap(inner, CodeIO, "timeline.Build", "build"))
	if !Is(outer, CodeIO) || !Is(outer, CodeInvalid) {
		t.Fatal("both codes should be found")
	}
	if Is(outer, CodeStale) {
		t.Fatal("stale is not in the chain")
	}
	if Is(errors.New("plain"), CodeInvalid) || Is(nil, CodeInvalid) {
		t.Fatal("plain and nil errors carry no code")
	}
}

func TestUnwrapReachesTheCause(t *testing.T) {
	err := Wrap(fs.ErrPermission, CodeIO, "op", "msg")
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatal("errors.Is should reach the cause")
	}
}
