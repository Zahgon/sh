//go:build js

package interp

import (
	"io"
	"time"
)

type stdinFile interface {
	io.ReadCloser
	SetReadDeadline(t time.Time) error
}

type jsReader struct {
	io.Reader
}

func (r jsReader) Close() error { _ = "STUB: not implemented"; return nil }

func (jsReader) SetReadDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }

func newPipe() (stdinFile, *io.PipeWriter, error) {
	_ = "STUB: not implemented"
	return *new(stdinFile), nil, nil
}

func newStdinFile(r io.Reader) (stdinFile, error) {
	_ = "STUB: not implemented"
	return *new(stdinFile), nil
}

func stdinTerminal(stdin stdinFile) (int, bool) { _ = "STUB: not implemented"; return 0, false }
