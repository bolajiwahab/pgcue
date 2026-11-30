package testutil

import (
	"errors"
	"strings"
)

// FailingWriter reports a deterministic output failure.
type FailingWriter struct{}

func (FailingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// RejectingWriter fails when output contains Needle.
type RejectingWriter struct{ Needle string }

func (w RejectingWriter) Write(p []byte) (int, error) {
	if strings.Contains(string(p), w.Needle) {
		return 0, errors.New("write failed")
	}
	return len(p), nil
}

// ErrorReader reports a deterministic input failure.
type ErrorReader struct{}

func (ErrorReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }
