package testutil

import "errors"

// FailingWriter reports a deterministic output failure.
type FailingWriter struct{}

func (FailingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// ErrorReader reports a deterministic input failure.
type ErrorReader struct{}

func (ErrorReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }
