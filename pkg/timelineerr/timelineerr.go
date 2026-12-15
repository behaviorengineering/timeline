// Package timelineerr holds the typed error every timeline package returns.
package timelineerr

import (
	"errors"
	"strings"
)

// Code names the kind of failure, so callers can branch without reading messages.
type Code string

// Codes the timeline packages return.
const (
	// CodeInvalid marks input that breaks the format, such as a missing or impossible date.
	CodeInvalid Code = "invalid"
	// CodeIO marks a file the package could not read or write.
	CodeIO Code = "io"
	// CodeStale marks output on disk that differs from a fresh build.
	CodeStale Code = "stale"
)

// Error is a failure with a stable code, the operation that failed, a message and an optional cause.
type Error struct {
	Code Code
	Op   string
	Msg  string
	Path string
	Err  error
}

// New returns an Error with no cause.
func New(code Code, op, msg string) *Error {
	return &Error{Code: code, Op: op, Msg: msg}
}

// Wrap returns an Error that keeps err as its cause.
func Wrap(err error, code Code, op, msg string) *Error {
	return &Error{Code: code, Op: op, Msg: msg, Err: err}
}

// WithPath returns a copy of e that names the file it concerns.
func (e *Error) WithPath(path string) *Error {
	c := *e
	c.Path = path
	return &c
}

// Error formats the failure as "op: path: msg: cause", leaving out empty parts.
func (e *Error) Error() string {
	parts := make([]string, 0, 4)
	for _, p := range []string{e.Op, e.Path, e.Msg} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

// Unwrap returns the cause.
func (e *Error) Unwrap() error { return e.Err }

// Is reports whether err carries code anywhere in its chain.
func Is(err error, code Code) bool {
	var e *Error
	for err != nil {
		if errors.As(err, &e) {
			if e.Code == code {
				return true
			}
			err = e.Err
			continue
		}
		return false
	}
	return false
}
