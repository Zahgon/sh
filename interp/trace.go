package interp

import (
	"bytes"
	"io"

	"mvdan.cc/sh/v3/syntax"
)

type tracer struct {
	buf       bytes.Buffer
	printer   *syntax.Printer
	output    io.Writer
	needsPlus bool
}

func (r *Runner) tracer() *tracer { _ = "STUB: not implemented"; return nil }

func (t *tracer) string(s string) { _ = "STUB: not implemented"; return }

func (t *tracer) stringf(f string, a ...any) { _ = "STUB: not implemented"; return }

func (t *tracer) expr(x syntax.Node) { _ = "STUB: not implemented"; return }

func (t *tracer) flush() { _ = "STUB: not implemented"; return }

func (t *tracer) newLineFlush() { _ = "STUB: not implemented"; return }

func quoteBash(s string) string { _ = "STUB: not implemented"; return "" }

func (t *tracer) call(cmd string, args ...string) { _ = "STUB: not implemented"; return }
