package interp

import (
	"context"
	"io"
	"io/fs"
	"iter"
	"os"
	"time"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

const (
	shellReplyPS3Var = "PS3"

	shellDefaultPS3 = "#? "

	shellReplyVar = "REPLY"

	fifoNamePrefix = "sh-interp-"
)

func (r *Runner) fillExpandConfig(ctx context.Context) { _ = "STUB: not implemented"; return }

func catShortcutArg(stmt *syntax.Stmt) *syntax.Word { _ = "STUB: not implemented"; return nil }

func (r *Runner) updateExpandOpts() { _ = "STUB: not implemented"; return }

func (r *Runner) expandErr(err error) { _ = "STUB: not implemented"; return }

func (r *Runner) arithm(expr syntax.ArithmExpr) int { _ = "STUB: not implemented"; return 0 }

func (r *Runner) fields(words ...*syntax.Word) []string { _ = "STUB: not implemented"; return nil }

func (r *Runner) literal(word *syntax.Word) string { _ = "STUB: not implemented"; return "" }

func (r *Runner) document(word *syntax.Word) string { _ = "STUB: not implemented"; return "" }

func (r *Runner) pattern(word *syntax.Word) string { _ = "STUB: not implemented"; return "" }

type expandEnv struct {
	r *Runner
}

var _ expand.WriteEnviron = expandEnv{}

func (e expandEnv) Get(name string) expand.Variable {
	_ = "STUB: not implemented"
	return *new(expand.Variable)
}

func (e expandEnv) Set(name string, vr expand.Variable) error {
	_ = "STUB: not implemented"
	return nil
}

func (e expandEnv) Each(fn func(name string, vr expand.Variable) bool) {
	_ = "STUB: not implemented"
	return
}

var todoPos syntax.Pos

func (r *Runner) handlerCtx(ctx context.Context, kind handlerKind, pos syntax.Pos) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func (r *Runner) out(s string) { _ = "STUB: not implemented"; return }

func (r *Runner) outf(format string, a ...any) { _ = "STUB: not implemented"; return }

func (r *Runner) errf(format string, a ...any) { _ = "STUB: not implemented"; return }

func (r *Runner) stop(ctx context.Context) bool { _ = "STUB: not implemented"; return false }

func (r *Runner) stmt(ctx context.Context, st *syntax.Stmt) { _ = "STUB: not implemented"; return }

func (r *Runner) stmtSync(ctx context.Context, st *syntax.Stmt) { _ = "STUB: not implemented"; return }

func (r *Runner) cmd(ctx context.Context, cm syntax.Command) { _ = "STUB: not implemented"; return }

func (r *Runner) trapCallback(ctx context.Context, callback, name string) {
	_ = "STUB: not implemented"
	return
}

func (r *Runner) flattenAssigns(args []*syntax.Assign) iter.Seq[*syntax.Assign] {
	_ = "STUB: not implemented"
	return nil
}

func match(pat, name string) bool { _ = "STUB: not implemented"; return false }

func elapsedString(d time.Duration, posix bool) string { _ = "STUB: not implemented"; return "" }

func (r *Runner) stmts(ctx context.Context, stmts []*syntax.Stmt) {
	_ = "STUB: not implemented"
	return
}

func (r *Runner) hdocReader(rd *syntax.Redirect) (*os.File, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *Runner) redir(ctx context.Context, rd *syntax.Redirect) (io.Closer, error) {
	_ = "STUB: not implemented"
	return *new(io.Closer), nil
}

func (r *Runner) loopStmtsBroken(ctx context.Context, stmts []*syntax.Stmt) bool {
	_ = "STUB: not implemented"
	return false
}

func (r *Runner) call(ctx context.Context, pos syntax.Pos, args []string) {
	_ = "STUB: not implemented"
	return
}

func (r *Runner) exec(ctx context.Context, pos syntax.Pos, args []string) {
	_ = "STUB: not implemented"
	return
}

func (r *Runner) open(ctx context.Context, path string, flags int, mode os.FileMode, print bool) (io.ReadWriteCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadWriteCloser), nil
}

func (r *Runner) stat(ctx context.Context, name string) (fs.FileInfo, error) {
	_ = "STUB: not implemented"
	return *new(fs.FileInfo), nil
}

func (r *Runner) lstat(ctx context.Context, name string) (fs.FileInfo, error) {
	_ = "STUB: not implemented"
	return *new(fs.FileInfo), nil
}
