//go:build !js

package interp

import (
	"io"
	"os"
)

type stdinFile = *os.File

func newPipe() (stdinFile, *os.File, error) {
	_ = "STUB: not implemented"
	return *new(stdinFile), nil, nil
}

func newStdinFile(r io.Reader) (stdinFile, error) {
	_ = "STUB: not implemented"
	return *new(stdinFile), nil
}

func stdinTerminal(stdin stdinFile) (int, bool) { _ = "STUB: not implemented"; return 0, false }
