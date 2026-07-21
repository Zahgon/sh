package interp

import (
	"bufio"
	"context"

	"mvdan.cc/sh/v3/syntax"
)

func IsBuiltin(name string) bool { _ = "STUB: not implemented"; return false }

func atoi(s string) int64 { _ = "STUB: not implemented"; return 0 }

type errBuiltinExitStatus exitStatus

func (e errBuiltinExitStatus) Error() string { _ = "STUB: not implemented"; return "" }

func (hc HandlerContext) Builtin(ctx context.Context, args []string) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Runner) builtin(ctx context.Context, pos syntax.Pos, name string, args []string) (exit exitStatus) {
	_ = "STUB: not implemented"
	return *new(exitStatus)
}

func mapfileSplit(delim byte, dropDelim bool) bufio.SplitFunc {
	_ = "STUB: not implemented"
	return *new(bufio.SplitFunc)
}

func (r *Runner) printOptLine(name string, enabled, supported bool) {
	_ = "STUB: not implemented"
	return
}

func (r *Runner) readLine(ctx context.Context, raw bool) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *Runner) changeDir(ctx context.Context, cmd, path string) uint8 {
	_ = "STUB: not implemented"
	return 0
}

func absPath(dir, path string) string { _ = "STUB: not implemented"; return "" }

func (r *Runner) absPath(path string) string { _ = "STUB: not implemented"; return "" }

type flagParser struct {
	current   string
	remaining []string
}

func (p *flagParser) more() bool { _ = "STUB: not implemented"; return false }

func (p *flagParser) flag() string { _ = "STUB: not implemented"; return "" }

func (p *flagParser) value() string { _ = "STUB: not implemented"; return "" }

func (p *flagParser) args() []string { _ = "STUB: not implemented"; return nil }

type getopts struct {
	argidx  int
	runeidx int
}

func (g *getopts) next(optstr string, args []string) (opt rune, optarg string, done bool) {
	_ = "STUB: not implemented"
	return 0, "", false
}

func (r *Runner) optStatusText(status bool) string { _ = "STUB: not implemented"; return "" }
