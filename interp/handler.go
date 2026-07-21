package interp

import (
	"context"
	"io"
	"io/fs"
	"os"
	"time"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

func HandlerCtx(ctx context.Context) HandlerContext {
	_ = "STUB: not implemented"
	return *new(HandlerContext)
}

type handlerCtxKey struct{}

type handlerKind int

const (
	_ handlerKind = iota
	handlerKindExec
	handlerKindCall
	handlerKindOpen
	handlerKindReadDir
	handlerKindStat
)

type HandlerContext struct {
	runner *Runner

	kind handlerKind

	Env expand.Environ

	Dir string

	Pos syntax.Pos

	Stdin io.Reader

	Stdout io.Writer

	Stderr io.Writer

	LastExitStatus int
}

type CallHandlerFunc func(ctx context.Context, args []string) ([]string, error)

type ExecHandlerFunc func(ctx context.Context, args []string) error

func DefaultExecHandler(killTimeout time.Duration) ExecHandlerFunc {
	_ = "STUB: not implemented"
	return *new(ExecHandlerFunc)
}

func checkStat(dir, file string, checkExec bool) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func winHasExt(file string) bool { _ = "STUB: not implemented"; return false }

func findExecutable(dir, file string, exts []string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func findFile(dir, file string, _ []string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func LookPath(env expand.Environ, file string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func LookPathDir(cwd string, env expand.Environ, file string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

type findAny = func(dir string, file string, exts []string) (string, error)

func lookPathDir(cwd string, env expand.Environ, file string, find findAny) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func scriptFromPathDir(cwd string, env expand.Environ, file string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func pathExts(env expand.Environ) []string { _ = "STUB: not implemented"; return nil }

type OpenHandlerFunc func(ctx context.Context, path string, flag int, perm os.FileMode) (io.ReadWriteCloser, error)

func DefaultOpenHandler() OpenHandlerFunc { _ = "STUB: not implemented"; return *new(OpenHandlerFunc) }

type ReadDirHandlerFunc func(ctx context.Context, path string) ([]fs.FileInfo, error)

type ReadDirHandlerFunc2 func(ctx context.Context, path string) ([]fs.DirEntry, error)

func DefaultReadDirHandler() ReadDirHandlerFunc {
	_ = "STUB: not implemented"
	return *new(ReadDirHandlerFunc)
}

func DefaultReadDirHandler2() ReadDirHandlerFunc2 {
	_ = "STUB: not implemented"
	return *new(ReadDirHandlerFunc2)
}

type StatHandlerFunc func(ctx context.Context, name string, followSymlinks bool) (fs.FileInfo, error)

func DefaultStatHandler() StatHandlerFunc { _ = "STUB: not implemented"; return *new(StatHandlerFunc) }
