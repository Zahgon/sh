package interp

import (
	"context"
	"io"
	mathrand "math/rand/v2"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

type Runner struct {
	Env expand.Environ

	writeEnv expand.WriteEnviron

	Dir string

	tempDir string

	Params []string

	Vars  map[string]expand.Variable
	Funcs map[string]*syntax.Stmt

	alias map[string]alias

	callHandler CallHandlerFunc

	execHandler ExecHandlerFunc

	execMiddlewares []func(ExecHandlerFunc) ExecHandlerFunc

	execHandlerIsDefault bool

	openHandler OpenHandlerFunc

	readDirHandler ReadDirHandlerFunc2

	statHandler StatHandlerFunc

	accessHandler AccessHandlerFunc

	procSubstHandler ProcSubstHandlerFunc

	procSubsts *procSubstRegistry

	stdin  stdinFile
	stdout io.Writer
	stderr io.Writer

	ecfg *expand.Config
	ectx context.Context

	didReset bool

	usedNew bool

	filename string

	rand *mathrand.Rand

	breakEnclosing, contnEnclosing int

	inLoop       bool
	inFunc       bool
	inSource     bool
	handlingTrap bool

	sourceSetParams bool

	noErrExit bool

	exit     exitStatus
	lastExit exitStatus

	lastExpandExit exitStatus

	bgProcs []bgProc

	bgStarted chan int

	opts runnerOpts

	origDir    string
	origParams []string
	origOpts   runnerOpts
	origStdin  stdinFile
	origStdout io.Writer
	origStderr io.Writer

	dirStack     []string
	dirBootstrap [1]string

	optState getopts

	keepRedirs bool

	callbackErr  string
	callbackExit string
}

type exitStatus struct {
	code uint8

	returning bool
	exiting   bool
	fatalExit bool

	err error
}

func (e *exitStatus) clear() { _ = "STUB: not implemented"; return }

func (e *exitStatus) ok() bool { _ = "STUB: not implemented"; return false }

func (e *exitStatus) oneIf(b bool) { _ = "STUB: not implemented"; return }

func (e *exitStatus) fatal(err error) { _ = "STUB: not implemented"; return }

func (e *exitStatus) fromHandlerError(err error) { _ = "STUB: not implemented"; return }

type bgProc struct {
	done chan struct{}

	exit *exitStatus

	id string

	started chan int
}

func (r *Runner) newBgProc() bgProc { _ = "STUB: not implemented"; return *new(bgProc) }

func (r *Runner) bgProcID(i int) string { _ = "STUB: not implemented"; return "" }

func (r *Runner) lookupBgProc(arg string) (bgProc, bool) {
	_ = "STUB: not implemented"
	return *new(bgProc), false
}

type alias struct {
	args  []*syntax.Word
	blank bool
}

func New(opts ...RunnerOption) (*Runner, error) { _ = "STUB: not implemented"; return nil, nil }

type RunnerOption func(*Runner) error

func Env(env expand.Environ) RunnerOption { _ = "STUB: not implemented"; return *new(RunnerOption) }

func Dir(path string) RunnerOption { _ = "STUB: not implemented"; return *new(RunnerOption) }

func Interactive(enabled bool) RunnerOption { _ = "STUB: not implemented"; return *new(RunnerOption) }

func Params(args ...string) RunnerOption { _ = "STUB: not implemented"; return *new(RunnerOption) }

func BashOpts(args ...string) RunnerOption { _ = "STUB: not implemented"; return *new(RunnerOption) }

func CallHandler(f CallHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func ExecHandler(f ExecHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func ExecHandlers(middlewares ...func(next ExecHandlerFunc) ExecHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func OpenHandler(f OpenHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func ReadDirHandler(f ReadDirHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func ReadDirHandler2(f ReadDirHandlerFunc2) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func StatHandler(f StatHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func AccessHandler(f AccessHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func ProcSubstHandler(f ProcSubstHandlerFunc) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func StdIO(in io.Reader, out, err io.Writer) RunnerOption {
	_ = "STUB: not implemented"
	return *new(RunnerOption)
}

func (r *Runner) posixOptByName(name string) *bool { _ = "STUB: not implemented"; return nil }

func (r *Runner) posixOptFlags() string { _ = "STUB: not implemented"; return "" }

func (r *Runner) posixOptByFlag(flag byte) *bool { _ = "STUB: not implemented"; return nil }

func (r *Runner) bashOptByName(name string) (status *bool, supported bool) {
	_ = "STUB: not implemented"
	return nil, false
}

type runnerOpts [len(posixOptsTable) + len(bashOptsTable)]bool

type posixOpt struct {
	flag byte
	name string
}

type bashOpt struct {
	name         string
	defaultState bool
	supported    bool
}

var posixOptsTable = [...]posixOpt{

	{'a', "allexport"},
	{'e', "errexit"},
	{'n', "noexec"},
	{'f', "noglob"},
	{'u', "nounset"},
	{'x', "xtrace"},
	{' ', "pipefail"},
}

var bashOptsTable = [...]bashOpt{

	{
		name:         "dotglob",
		defaultState: false,
		supported:    true,
	},
	{
		name:         "expand_aliases",
		defaultState: false,
		supported:    true,
	},
	{
		name:         "extglob",
		defaultState: false,
		supported:    true,
	},
	{
		name:         "globstar",
		defaultState: false,
		supported:    true,
	},
	{
		name:         "nocaseglob",
		defaultState: false,
		supported:    true,
	},
	{
		name:         "nullglob",
		defaultState: false,
		supported:    true,
	},

	{name: "assoc_expand_once"},
	{name: "autocd"},
	{name: "cdable_vars"},
	{name: "cdspell"},
	{name: "checkhash"},
	{name: "checkjobs"},
	{
		name:         "checkwinsize",
		defaultState: true,
	},
	{
		name:         "cmdhist",
		defaultState: true,
	},
	{name: "compat31"},
	{name: "compat32"},
	{name: "compat40"},
	{name: "compat41"},
	{name: "compat42"},
	{name: "compat43"},
	{name: "compat44"},
	{
		name:         "complete_fullquote",
		defaultState: true,
	},
	{name: "direxpand"},
	{name: "dirspell"},
	{name: "execfail"},
	{name: "extdebug"},
	{
		name:         "extquote",
		defaultState: true,
	},
	{name: "failglob"},
	{
		name:         "force_fignore",
		defaultState: true,
	},
	{name: "globasciiranges"},
	{name: "gnu_errfmt"},
	{name: "histappend"},
	{name: "histreedit"},
	{name: "histverify"},
	{
		name:         "hostcomplete",
		defaultState: true,
	},
	{name: "huponexit"},
	{
		name:         "inherit_errexit",
		defaultState: true,
	},
	{
		name:         "interactive_comments",
		defaultState: true,
	},
	{name: "lastpipe"},
	{name: "lithist"},
	{name: "localvar_inherit"},
	{name: "localvar_unset"},
	{name: "login_shell"},
	{name: "mailwarn"},
	{name: "no_empty_cmd_completion"},
	{name: "nocasematch"},
	{
		name:         "progcomp",
		defaultState: true,
	},
	{name: "progcomp_alias"},
	{
		name:         "promptvars",
		defaultState: true,
	},
	{name: "restricted_shell"},
	{name: "shift_verbose"},
	{
		name:         "sourcepath",
		defaultState: true,
	},
	{name: "xpg_echo"},
}

const (
	optAllExport = iota
	optErrExit
	optNoExec
	optNoGlob
	optNoUnset
	optXTrace
	optPipeFail

	optDotGlob
	optExpandAliases
	optExtGlob
	optGlobStar
	optNoCaseGlob
	optNullGlob
)

func (r *Runner) Reset() { _ = "STUB: not implemented"; return }

type ExitStatus uint8

func (s ExitStatus) Error() string { _ = "STUB: not implemented"; return "" }

//go:fix inline
func NewExitStatus(status uint8) error { _ = "STUB: not implemented"; return nil }

//go:fix inline
func IsExitStatus(err error) (status uint8, ok bool) { _ = "STUB: not implemented"; return 0, false }

func (r *Runner) Run(ctx context.Context, node syntax.Node) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Runner) Exited() bool { _ = "STUB: not implemented"; return false }

func (r *Runner) Subshell() *Runner { _ = "STUB: not implemented"; return nil }

func (r *Runner) subshell(background bool) *Runner { _ = "STUB: not implemented"; return nil }
