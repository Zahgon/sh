package interp

import (
	"errors"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

func newOverlayEnviron(parent expand.Environ, background bool) *overlayEnviron {
	_ = "STUB: not implemented"
	return nil
}

type overlayEnviron struct {
	parent expand.Environ

	values map[string]namedVariable

	funcScope bool
}

type namedVariable struct {
	Name string
	expand.Variable
}

func (o *overlayEnviron) normalize(name string) string { _ = "STUB: not implemented"; return "" }

func (o *overlayEnviron) Get(name string) expand.Variable {
	_ = "STUB: not implemented"
	return *new(expand.Variable)
}

func (o *overlayEnviron) Set(name string, vr expand.Variable) error {
	_ = "STUB: not implemented"
	return nil
}

func (o *overlayEnviron) Each(f func(name string, vr expand.Variable) bool) {
	_ = "STUB: not implemented"
	return
}

func execEnv(env expand.Environ) []string { _ = "STUB: not implemented"; return nil }

func (r *Runner) lookupVar(name string) expand.Variable {
	_ = "STUB: not implemented"
	return *new(expand.Variable)
}

func (r *Runner) envGet(name string) string { _ = "STUB: not implemented"; return "" }

func (r *Runner) delVar(name string) { _ = "STUB: not implemented"; return }

func (r *Runner) setVarString(name, value string) { _ = "STUB: not implemented"; return }

func (r *Runner) setVar(name string, vr expand.Variable) { _ = "STUB: not implemented"; return }

var errReadOnly = errors.New("readonly variable")

const randomMax = 32768

func (r *Runner) setVarErr(name string, vr expand.Variable) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Runner) setVarWithIndex(prev expand.Variable, name string, index syntax.ArithmExpr, vr expand.Variable) {
	_ = "STUB: not implemented"
	return
}

func cutElemSubscript(arg string) (name, sub string, ok bool) {
	_ = "STUB: not implemented"
	return "", "", false
}

func (r *Runner) unsetElem(name, sub string) { _ = "STUB: not implemented"; return }

func (r *Runner) setFunc(name string, body *syntax.Stmt) { _ = "STUB: not implemented"; return }

func stringIndex(index syntax.ArithmExpr) bool { _ = "STUB: not implemented"; return false }

func (r *Runner) assignVal(name string, prev expand.Variable, as *syntax.Assign, valType string) (string, expand.Variable) {
	_ = "STUB: not implemented"
	return "", *new(expand.Variable)
}
