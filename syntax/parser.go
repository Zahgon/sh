package syntax

import (
	"fmt"
	"io"
	"iter"
)

type ParserOption func(*Parser)

func KeepComments(enabled bool) ParserOption { _ = "STUB: not implemented"; return *new(ParserOption) }

type LangVariant int

const (
	LangBash LangVariant = 1 << iota

	LangPOSIX

	LangMirBSDKorn

	LangBats

	LangZsh

	langResolvedVariantsCount = iota

	LangAuto LangVariant = 1 << langResolvedVariantsCount

	langBashLegacy LangVariant = 0

	langResolvedVariants = LangBash | LangPOSIX | LangMirBSDKorn | LangBats | LangZsh

	langBashLike = LangBash | LangBats
)

func Variant(l LangVariant) ParserOption { _ = "STUB: not implemented"; return *new(ParserOption) }

func (l LangVariant) String() string { _ = "STUB: not implemented"; return "" }

func (l *LangVariant) Set(s string) error { _ = "STUB: not implemented"; return nil }

func (l LangVariant) in(l2 LangVariant) bool { _ = "STUB: not implemented"; return false }

func (l LangVariant) count() int { _ = "STUB: not implemented"; return 0 }

func (l LangVariant) index() int { _ = "STUB: not implemented"; return 0 }

func (l LangVariant) bits() iter.Seq[LangVariant] { _ = "STUB: not implemented"; return nil }

func StopAt(word string) ParserOption { _ = "STUB: not implemented"; return *new(ParserOption) }

func RecoverErrors(maximum int) ParserOption { _ = "STUB: not implemented"; return *new(ParserOption) }

func NewParser(options ...ParserOption) *Parser { _ = "STUB: not implemented"; return nil }

func (p *Parser) Parse(r io.Reader, name string) (*File, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *Parser) Stmts(r io.Reader, fn func(*Stmt) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (p *Parser) StmtsSeq(r io.Reader) iter.Seq2[*Stmt, error] {
	_ = "STUB: not implemented"
	return nil
}

type wrappedReader struct {
	p  *Parser
	rd io.Reader

	lastLine    int64
	accumulated []*Stmt
	yield       func([]*Stmt, error) bool
}

func (w *wrappedReader) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (p *Parser) Interactive(r io.Reader, fn func([]*Stmt) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (p *Parser) InteractiveSeq(r io.Reader) iter.Seq2[[]*Stmt, error] {
	_ = "STUB: not implemented"
	return nil
}

func (p *Parser) Words(r io.Reader, fn func(*Word) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (p *Parser) WordsSeq(r io.Reader) iter.Seq2[*Word, error] {
	_ = "STUB: not implemented"
	return nil
}

func (p *Parser) Document(r io.Reader) (*Word, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *Parser) Arithmetic(r io.Reader) (ArithmExpr, error) {
	_ = "STUB: not implemented"
	return *new(ArithmExpr), nil
}

type Parser struct {
	src io.Reader
	bs  []byte
	bsp uint
	r   rune
	w   int

	f *File

	spaced bool

	err     error
	readErr error
	readEOF bool

	tok token
	val string

	offs, line, col int64

	pos Pos

	quote   quoteState
	eqlOffs int

	keepComments bool
	lang         LangVariant

	stopAt []byte

	recoveredErrors  int
	recoverErrorsMax int

	forbidNested bool

	buriedHdocs int
	heredocs    []*Redirect

	hdocStops [][]byte

	parsingDoc bool

	openNodes int

	openBquotes int

	openBquoteDbls int

	lastBquoteEsc int

	rxOpenParens int
	rxFirstPart  bool

	accComs []Comment
	curComs *[]Comment

	litBatch  []Lit
	wordBatch []wordAlloc

	readBuf [bufSize]byte
	litBuf  [bufSize]byte
	litBs   []byte
}

func (p *Parser) Incomplete() bool { _ = "STUB: not implemented"; return false }

const bufSize = 1 << 10

func (p *Parser) reset() { _ = "STUB: not implemented"; return }

func (p *Parser) nextPos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (p *Parser) lit(pos Pos, val string) *Lit { _ = "STUB: not implemented"; return nil }

type wordAlloc struct {
	word  Word
	parts [1]WordPart
}

func (p *Parser) wordAnyNumber() *Word { _ = "STUB: not implemented"; return nil }

func (p *Parser) wordOne(part WordPart) *Word { _ = "STUB: not implemented"; return nil }

func (p *Parser) call(w *Word) *CallExpr { _ = "STUB: not implemented"; return nil }

type quoteState uint32

const (
	noState quoteState = 1 << iota

	runeByRune

	unquotedWordCont

	subCmd
	subCmdBckquo

	subCmdBraces
	dblQuotes
	hdocWord
	hdocBody
	hdocBodyTabs
	arithmExpr
	arithmExprLet
	arithmExprCmd
	testExpr
	testExprRegexp
	switchCase

	paramExpArithm

	paramExpSlice
	paramExpRepl
	paramExpExp
	arrayElems

	allKeepSpaces = runeByRune | paramExpRepl | dblQuotes | hdocBody |
		hdocBodyTabs | paramExpRepl | paramExpExp
	allRegTokens = noState | unquotedWordCont | subCmd | subCmdBckquo | subCmdBraces |
		hdocWord | switchCase | arrayElems | testExpr
	allArithmExpr = arithmExpr | arithmExprLet | arithmExprCmd |
		paramExpArithm | paramExpSlice
	allParamExp = paramExpArithm | paramExpSlice | paramExpRepl | paramExpExp
)

type saveState struct {
	quote       quoteState
	buriedHdocs int
}

func (p *Parser) preNested(quote quoteState) (s saveState) {
	_ = "STUB: not implemented"
	return *new(saveState)
}

func (p *Parser) postNested(s saveState) { _ = "STUB: not implemented"; return }

func (p *Parser) unquotedWordBytes(w *Word) ([]byte, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (p *Parser) unquotedWordPart(buf []byte, wp WordPart, quotes bool) (_ []byte, quoted bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (p *Parser) doHeredocs() { _ = "STUB: not implemented"; return }

func (p *Parser) got(tok token) bool { _ = "STUB: not implemented"; return false }

func (p *Parser) gotRsrv(val string) (Pos, bool) {
	_ = "STUB: not implemented"
	return *new(Pos), false
}

func (p *Parser) recoverError() bool { _ = "STUB: not implemented"; return false }

type noQuote string

func (s noQuote) Format(f fmt.State, verb rune) { _ = "STUB: not implemented"; return }

func (t token) Format(f fmt.State, verb rune) { _ = "STUB: not implemented"; return }

func (p *Parser) followErr(pos Pos, left, right any) { _ = "STUB: not implemented"; return }

func (p *Parser) followErrExp(pos Pos, left any) { _ = "STUB: not implemented"; return }

func (p *Parser) follow(lpos Pos, left string, tok token) { _ = "STUB: not implemented"; return }

func (p *Parser) followRsrv(lpos Pos, left, val string) Pos {
	_ = "STUB: not implemented"
	return *new(Pos)
}

func (p *Parser) followStmts(left string, lpos Pos, stops ...string) ([]*Stmt, []Comment) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *Parser) followWordTok(tok token, pos Pos) *Word { _ = "STUB: not implemented"; return nil }

func (p *Parser) stmtEnd(n Node, start, end string) Pos {
	_ = "STUB: not implemented"
	return *new(Pos)
}

func (p *Parser) quoteErr(lpos Pos, quote token) { _ = "STUB: not implemented"; return }

func (p *Parser) matchingErr(lpos Pos, left, right token) { _ = "STUB: not implemented"; return }

func (p *Parser) matched(lpos Pos, left, right token) Pos {
	_ = "STUB: not implemented"
	return *new(Pos)
}

func (p *Parser) errPass(err error) { _ = "STUB: not implemented"; return }

func IsIncomplete(err error) bool { _ = "STUB: not implemented"; return false }

func IsKeyword(word string) bool { _ = "STUB: not implemented"; return false }

type ParseError struct {
	Filename string
	Pos      Pos
	Text     string

	Incomplete bool
}

func (e ParseError) Error() string { _ = "STUB: not implemented"; return "" }

type LangError struct {
	Filename string
	Pos      Pos

	Feature string

	Langs []LangVariant

	LangUsed LangVariant
}

func (e LangError) Error() string { _ = "STUB: not implemented"; return "" }

func (p *Parser) posErr(pos Pos, format string, args ...any) { _ = "STUB: not implemented"; return }

func (p *Parser) curErr(format string, args ...any) { _ = "STUB: not implemented"; return }

func (p *Parser) checkLang(pos Pos, langSet LangVariant, format string, a ...any) {
	_ = "STUB: not implemented"
	return
}

func (p *Parser) stmts(yield func(*Stmt, error) bool, stops ...string) {
	_ = "STUB: not implemented"
	return
}

func (p *Parser) stmtList(stops ...string) ([]*Stmt, []Comment) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *Parser) invalidStmtStart() { _ = "STUB: not implemented"; return }

func (p *Parser) getWord() *Word { _ = "STUB: not implemented"; return nil }

func (p *Parser) getLit() *Lit { _ = "STUB: not implemented"; return nil }

func (p *Parser) wordParts(wps []WordPart) []WordPart { _ = "STUB: not implemented"; return nil }

func (p *Parser) ensureNoNested(pos Pos) { _ = "STUB: not implemented"; return }

func (p *Parser) wordPart() WordPart { _ = "STUB: not implemented"; return *new(WordPart) }

func (p *Parser) cmdSubst() *CmdSubst { _ = "STUB: not implemented"; return nil }

func (p *Parser) dblQuoted() *DblQuoted { _ = "STUB: not implemented"; return nil }

func (p *Parser) paramExp() *ParamExp { _ = "STUB: not implemented"; return nil }

func (p *Parser) paramNameStart(pe *ParamExp) bool { _ = "STUB: not implemented"; return false }

func (p *Parser) nestedParameterStart(pe *ParamExp) (left token, quotePos Pos) {
	_ = "STUB: not implemented"
	return *new(token), *new(Pos)
}

func (p *Parser) paramExpParameter(pe *ParamExp) *ParamExp { _ = "STUB: not implemented"; return nil }

func (p *Parser) paramExpExp() *Expansion { _ = "STUB: not implemented"; return nil }

func (p *Parser) eitherIndex() ArithmExpr { _ = "STUB: not implemented"; return *new(ArithmExpr) }

func (p *Parser) zshSubFlags() *FlagsArithm { _ = "STUB: not implemented"; return nil }

func (p *Parser) stopToken() bool { _ = "STUB: not implemented"; return false }

func (p *Parser) backquoteEnd() bool { _ = "STUB: not implemented"; return false }

func ValidName(val string) bool { _ = "STUB: not implemented"; return false }

func numberLiteral[T string | []byte](val T) bool { _ = "STUB: not implemented"; return false }

func (p *Parser) hasValidIdent() bool { _ = "STUB: not implemented"; return false }

func (p *Parser) getAssign(needEqual bool) *Assign { _ = "STUB: not implemented"; return nil }

func (p *Parser) peekRedir() bool { _ = "STUB: not implemented"; return false }

func (p *Parser) doRedirect(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) getStmt(readEnd, binCmd, fnBody bool) *Stmt { _ = "STUB: not implemented"; return nil }

func (p *Parser) gotStmtPipe(s *Stmt, binCmd bool) *Stmt { _ = "STUB: not implemented"; return nil }

func (p *Parser) subshell(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) arithmExpCmd(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) block(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) ifClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) whileClause(s *Stmt, until bool) { _ = "STUB: not implemented"; return }

func (p *Parser) forClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) loop(fpos Pos) Loop { _ = "STUB: not implemented"; return *new(Loop) }

func (p *Parser) wordIter(ftok string, fpos Pos) *WordIter { _ = "STUB: not implemented"; return nil }

func (p *Parser) selectClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) caseClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) caseItems(stop string) (items []*CaseItem) { _ = "STUB: not implemented"; return nil }

func (p *Parser) testClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) testExprBinary(pastAndOr bool) TestExpr {
	_ = "STUB: not implemented"
	return *new(TestExpr)
}

func (p *Parser) testExprUnary() TestExpr { _ = "STUB: not implemented"; return *new(TestExpr) }

func (p *Parser) declClause(s *Stmt) { _ = "STUB: not implemented"; return }

func isBashCompoundCommand(tok token, val string) bool { _ = "STUB: not implemented"; return false }

func (p *Parser) timeClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) coprocClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) letClause(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) bashFuncDecl(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) testDecl(s *Stmt) { _ = "STUB: not implemented"; return }

func (p *Parser) unexpectedInCallExpr(ce *CallExpr) { _ = "STUB: not implemented"; return }

func (p *Parser) callExpr(s *Stmt, w *Word, assign bool) { _ = "STUB: not implemented"; return }

func (p *Parser) funcDecl(s *Stmt, pos Pos, long, withParens bool, names ...*Lit) {
	_ = "STUB: not implemented"
	return
}
