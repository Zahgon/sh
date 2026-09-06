package syntax

import (
	"bufio"
	"io"
	"text/tabwriter"
)

type PrinterOption func(*Printer)

func Indent(spaces uint) PrinterOption { _ = "STUB: not implemented"; return *new(PrinterOption) }

func BinaryNextLine(enabled bool) PrinterOption {
	_ = "STUB: not implemented"
	return *new(PrinterOption)
}

func SwitchCaseIndent(enabled bool) PrinterOption {
	_ = "STUB: not implemented"
	return *new(PrinterOption)
}

func SpaceRedirects(enabled bool) PrinterOption {
	_ = "STUB: not implemented"
	return *new(PrinterOption)
}

func KeepPadding(enabled bool) PrinterOption { _ = "STUB: not implemented"; return *new(PrinterOption) }

func Minify(enabled bool) PrinterOption { _ = "STUB: not implemented"; return *new(PrinterOption) }

func SingleLine(enabled bool) PrinterOption { _ = "STUB: not implemented"; return *new(PrinterOption) }

func FunctionNextLine(enabled bool) PrinterOption {
	_ = "STUB: not implemented"
	return *new(PrinterOption)
}

func BlockNextLine(enabled bool) PrinterOption {
	_ = "STUB: not implemented"
	return *new(PrinterOption)
}

func NewPrinter(opts ...PrinterOption) *Printer { _ = "STUB: not implemented"; return nil }

func (p *Printer) Print(w io.Writer, node Node) error { _ = "STUB: not implemented"; return nil }

type bufWriter interface {
	Write([]byte) (int, error)
	WriteString(string) (int, error)
	WriteByte(byte) error
	Reset(io.Writer)
	Flush() error
}

type colCounter struct {
	*bufio.Writer
	column    int
	lineStart bool
}

func (c *colCounter) addByte(b byte) { _ = "STUB: not implemented"; return }

func (c *colCounter) WriteByte(b byte) error { _ = "STUB: not implemented"; return nil }

func (c *colCounter) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (c *colCounter) WriteString(s string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (c *colCounter) Reset(w io.Writer) { _ = "STUB: not implemented"; return }

type Printer struct {
	w         bufWriter
	tabWriter *tabwriter.Writer
	cols      colCounter

	indentSpaces   uint
	binNextLine    bool
	swtCaseIndent  bool
	spaceRedirects bool
	keepPadding    bool
	minify         bool
	singleLine     bool
	funcNextLine   bool
	blockNextLine  bool

	wantSpace wantSpaceState

	wantNewline bool
	mustNewline bool
	wroteSemi   bool

	pendingComments []Comment

	firstLine bool

	line uint

	lastLevel uint

	level uint

	levelIncs []bool

	nestedBinary bool

	pendingHdocs []*Redirect

	tabsPrinter *Printer
}

func (p *Printer) reset() { _ = "STUB: not implemented"; return }

func (p *Printer) spaces(n uint) { _ = "STUB: not implemented"; return }

func (p *Printer) space() { _ = "STUB: not implemented"; return }

func (p *Printer) spacePad(pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) wantsNewline(pos Pos, escapingNewline bool) bool {
	_ = "STUB: not implemented"
	return false
}

func (p *Printer) bslashNewl() { _ = "STUB: not implemented"; return }

func (p *Printer) spacedString(s string, pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) spacedToken(s string, pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) semiOrNewl(s string, pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) writeLit(s string) { _ = "STUB: not implemented"; return }

func (p *Printer) incLevel() { _ = "STUB: not implemented"; return }

func (p *Printer) decLevel() { _ = "STUB: not implemented"; return }

func (p *Printer) indent() { _ = "STUB: not implemented"; return }

func (p *Printer) newline(pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) advanceLine(line uint) { _ = "STUB: not implemented"; return }

func (p *Printer) flushHeredocs() { _ = "STUB: not implemented"; return }

func (p *Printer) newlines(pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) rightParen(pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) closingParen(stmts []*Stmt, last []Comment, openPos, closePos Pos) {
	_ = "STUB: not implemented"
	return
}

func (p *Printer) semiRsrv(s string, pos Pos) { _ = "STUB: not implemented"; return }

func (p *Printer) flushComments() { _ = "STUB: not implemented"; return }

func (p *Printer) comments(comments ...Comment) { _ = "STUB: not implemented"; return }

func (p *Printer) wordParts(wps []WordPart, quoted bool) { _ = "STUB: not implemented"; return }

func (p *Printer) wordPart(wp, next WordPart) { _ = "STUB: not implemented"; return }

func (p *Printer) dblQuoted(dq *DblQuoted) { _ = "STUB: not implemented"; return }

func (p *Printer) wroteIndex(index ArithmExpr) bool { _ = "STUB: not implemented"; return false }

func (p *Printer) paramExp(pe *ParamExp) { _ = "STUB: not implemented"; return }

func (p *Printer) cmdSubst(cs *CmdSubst) { _ = "STUB: not implemented"; return }

func (p *Printer) loop(loop Loop) { _ = "STUB: not implemented"; return }

func (p *Printer) arithmExpr(expr ArithmExpr, compact, spacePlusMinus bool) {
	_ = "STUB: not implemented"
	return
}

func (p *Printer) arithmExprRecurse(expr ArithmExpr, compact, spacePlusMinus bool) {
	_ = "STUB: not implemented"
	return
}

func (p *Printer) testExpr(expr TestExpr) { _ = "STUB: not implemented"; return }

func (p *Printer) testExprSameLine(expr TestExpr) { _ = "STUB: not implemented"; return }

func (p *Printer) word(w *Word) { _ = "STUB: not implemented"; return }

func (p *Printer) unquotedWord(w *Word) { _ = "STUB: not implemented"; return }

func (p *Printer) wordJoin(ws []*Word) { _ = "STUB: not implemented"; return }

func (p *Printer) casePatternJoin(pats []*Word) { _ = "STUB: not implemented"; return }

func (p *Printer) elemJoin(elems []*ArrayElem, last []Comment) { _ = "STUB: not implemented"; return }

func (p *Printer) stmt(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Printer) printRedirsUntil(redirs []*Redirect, startRedirs int, pos Pos) int {
	_ = "STUB: not implemented"
	return 0
}

func (p *Printer) command(cmd Command, redirs []*Redirect) (startRedirs int) {
	_ = "STUB: not implemented"
	return 0
}

func (p *Printer) ifClause(ic *IfClause, elif bool) { _ = "STUB: not implemented"; return }

func (p *Printer) stmtList(stmts []*Stmt, last []Comment) { _ = "STUB: not implemented"; return }

func (p *Printer) staysOnSameLine(s *Stmt, pos Pos) bool { _ = "STUB: not implemented"; return false }

func (p *Printer) stmtsForceNewline(stmts []*Stmt, last []Comment, closing Pos) bool {
	_ = "STUB: not implemented"
	return false
}

func (p *Printer) blockNewline(stmts []*Stmt, last []Comment, closing Pos) bool {
	_ = "STUB: not implemented"
	return false
}

func (p *Printer) keepBlockNewline(startLine uint, pos Pos) bool {
	_ = "STUB: not implemented"
	return false
}

func (p *Printer) nestedStmts(stmts []*Stmt, last []Comment, closing Pos) {
	_ = "STUB: not implemented"
	return
}

func (p *Printer) assigns(assigns []*Assign) { _ = "STUB: not implemented"; return }

type wantSpaceState uint8

const (
	spaceNotRequired wantSpaceState = iota
	spaceRequired
	spaceWritten
)

type extraIndenter struct {
	bufWriter
	baseIndent int

	firstIndent int
	firstChange int
	curLine     []byte
}

func (e *extraIndenter) WriteByte(b byte) error { _ = "STUB: not implemented"; return nil }

func (e *extraIndenter) writeEscapingTabs(line []byte) { _ = "STUB: not implemented"; return }

func (e *extraIndenter) sink() bufWriter { _ = "STUB: not implemented"; return *new(bufWriter) }

func (e *extraIndenter) WriteString(s string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *extraIndenter) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func startsWithLparen(node Node) bool { _ = "STUB: not implemented"; return false }

func endsWithRparen(node Node) bool { _ = "STUB: not implemented"; return false }
