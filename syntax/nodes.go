package syntax

import (
	"math"
)

type Node interface {
	Pos() Pos

	End() Pos
}

type File struct {
	Name string

	Stmts []*Stmt
	Last  []Comment
}

func (f *File) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (f *File) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func stmtsPos(stmts []*Stmt, last []Comment) Pos { _ = "STUB: not implemented"; return *new(Pos) }

func stmtsEnd(stmts []*Stmt, last []Comment) Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Pos struct {
	offs, lineCol uint32
}

const (
	offsetRecovered = math.MaxUint32 - 10
	offsetMax       = math.MaxUint32 - 11

	lineBitSize = 18
	lineMax     = (1 << lineBitSize) - 1

	colBitSize = 32 - lineBitSize
	colMax     = (1 << colBitSize) - 1
	colBitMask = colMax
)

func NewPos(offset, line, column uint) Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (p Pos) Offset() uint { _ = "STUB: not implemented"; return 0 }

func (p Pos) Line() uint { _ = "STUB: not implemented"; return 0 }

func (p Pos) Col() uint { _ = "STUB: not implemented"; return 0 }

func (p Pos) String() string { _ = "STUB: not implemented"; return "" }

func (p Pos) IsValid() bool { _ = "STUB: not implemented"; return false }

var recoveredPos = Pos{offs: offsetRecovered}

func (p Pos) IsRecovered() bool { _ = "STUB: not implemented"; return false }

func (p Pos) After(p2 Pos) bool { _ = "STUB: not implemented"; return false }

func posAddCol(p Pos, n int) Pos { _ = "STUB: not implemented"; return *new(Pos) }

func posMax(p1, p2 Pos) Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Comment struct {
	Hash Pos
	Text string
}

func (c *Comment) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *Comment) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Stmt struct {
	Comments   []Comment
	Cmd        Command
	Position   Pos
	Semicolon  Pos
	Negated    bool
	Background bool
	Coprocess  bool
	Disown     bool

	Redirs []*Redirect
}

func (s *Stmt) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (s *Stmt) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Command interface {
	Node
	commandNode()
}

func (*CallExpr) commandNode()     { _ = "STUB: not implemented"; return }
func (*IfClause) commandNode()     { _ = "STUB: not implemented"; return }
func (*WhileClause) commandNode()  { _ = "STUB: not implemented"; return }
func (*ForClause) commandNode()    { _ = "STUB: not implemented"; return }
func (*CaseClause) commandNode()   { _ = "STUB: not implemented"; return }
func (*Block) commandNode()        { _ = "STUB: not implemented"; return }
func (*Subshell) commandNode()     { _ = "STUB: not implemented"; return }
func (*BinaryCmd) commandNode()    { _ = "STUB: not implemented"; return }
func (*FuncDecl) commandNode()     { _ = "STUB: not implemented"; return }
func (*ArithmCmd) commandNode()    { _ = "STUB: not implemented"; return }
func (*TestClause) commandNode()   { _ = "STUB: not implemented"; return }
func (*DeclClause) commandNode()   { _ = "STUB: not implemented"; return }
func (*LetClause) commandNode()    { _ = "STUB: not implemented"; return }
func (*TimeClause) commandNode()   { _ = "STUB: not implemented"; return }
func (*CoprocClause) commandNode() { _ = "STUB: not implemented"; return }
func (*TestDecl) commandNode()     { _ = "STUB: not implemented"; return }

type Assign struct {
	Append bool
	Naked  bool
	Name   *Lit
	Index  ArithmExpr
	Value  *Word
	Array  *ArrayExpr
}

func (a *Assign) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (a *Assign) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Redirect struct {
	OpPos Pos
	Op    RedirOperator
	N     *Lit
	Word  *Word
	Hdoc  *Word
}

func (r *Redirect) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (r *Redirect) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type CallExpr struct {
	Assigns []*Assign
	Args    []*Word
}

func (c *CallExpr) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (c *CallExpr) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Subshell struct {
	Lparen, Rparen Pos

	Stmts []*Stmt
	Last  []Comment
}

func (s *Subshell) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (s *Subshell) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Block struct {
	Lbrace, Rbrace Pos

	Stmts []*Stmt
	Last  []Comment
}

func (b *Block) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (b *Block) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type IfClause struct {
	Position Pos
	ThenPos  Pos
	FiPos    Pos

	Cond     []*Stmt
	CondLast []Comment
	Then     []*Stmt
	ThenLast []Comment

	Else *IfClause

	Last []Comment
}

func (c *IfClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *IfClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type WhileClause struct {
	WhilePos, DoPos, DonePos Pos
	Until                    bool

	Cond     []*Stmt
	CondLast []Comment
	Do       []*Stmt
	DoLast   []Comment
}

func (w *WhileClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (w *WhileClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ForClause struct {
	ForPos, DoPos, DonePos Pos
	Select                 bool
	Braces                 bool
	Loop                   Loop

	Do     []*Stmt
	DoLast []Comment
}

func (f *ForClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (f *ForClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Loop interface {
	Node
	loopNode()
}

func (*WordIter) loopNode()   { _ = "STUB: not implemented"; return }
func (*CStyleLoop) loopNode() { _ = "STUB: not implemented"; return }

type WordIter struct {
	Name  *Lit
	InPos Pos
	Items []*Word
}

func (w *WordIter) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (w *WordIter) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type CStyleLoop struct {
	Lparen, Rparen Pos

	Init, Cond, Post ArithmExpr
}

func (c *CStyleLoop) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *CStyleLoop) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type BinaryCmd struct {
	OpPos Pos
	Op    BinCmdOperator
	X, Y  *Stmt
}

func (b *BinaryCmd) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (b *BinaryCmd) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type FuncDecl struct {
	Position Pos
	RsrvWord bool
	Parens   bool

	Name  *Lit
	Names []*Lit

	Body *Stmt
}

func (f *FuncDecl) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (f *FuncDecl) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type Word struct {
	Parts []WordPart
}

func (w *Word) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (w *Word) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (w *Word) Lit() string { _ = "STUB: not implemented"; return "" }

type WordPart interface {
	Node
	wordPartNode()
}

func (*Lit) wordPartNode()       { _ = "STUB: not implemented"; return }
func (*SglQuoted) wordPartNode() { _ = "STUB: not implemented"; return }
func (*DblQuoted) wordPartNode() { _ = "STUB: not implemented"; return }
func (*ParamExp) wordPartNode()  { _ = "STUB: not implemented"; return }
func (*CmdSubst) wordPartNode()  { _ = "STUB: not implemented"; return }
func (*ArithmExp) wordPartNode() { _ = "STUB: not implemented"; return }
func (*ProcSubst) wordPartNode() { _ = "STUB: not implemented"; return }
func (*ExtGlob) wordPartNode()   { _ = "STUB: not implemented"; return }
func (*BraceExp) wordPartNode()  { _ = "STUB: not implemented"; return }

type Lit struct {
	ValuePos, ValueEnd Pos
	Value              string
}

func (l *Lit) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (l *Lit) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type SglQuoted struct {
	Left, Right Pos
	Dollar      bool
	Value       string
}

func (q *SglQuoted) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (q *SglQuoted) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type DblQuoted struct {
	Left, Right Pos
	Dollar      bool
	Parts       []WordPart
}

func (q *DblQuoted) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (q *DblQuoted) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type CmdSubst struct {
	Left, Right Pos

	Stmts []*Stmt
	Last  []Comment

	Backquotes bool
	TempFile   bool
	ReplyVar   bool
}

func (c *CmdSubst) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *CmdSubst) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type OptState uint8

const (
	OptUnset OptState = iota
	OptOn
	OptOff
)

type ParamExp struct {
	Dollar, Rbrace Pos

	Short bool

	Flags *Lit

	Excl   bool
	Length bool
	Width  bool
	IsSet  bool

	Split     OptState
	GlobSubst OptState
	RcExpand  OptState

	Param *Lit

	NestedParam WordPart

	Index ArithmExpr

	Modifiers []*Lit
	Slice     *Slice
	Repl      *Replace
	Names     ParNamesOperator
	Exp       *Expansion
}

func (p *ParamExp) simple() bool { _ = "STUB: not implemented"; return false }

func (p *ParamExp) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (p *ParamExp) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (p *ParamExp) nakedIndex() bool { _ = "STUB: not implemented"; return false }

type Slice struct {
	Offset, Length ArithmExpr
}

type Replace struct {
	All        bool
	Orig, With *Word
}

type Expansion struct {
	Op   ParExpOperator
	Word *Word
}

type ArithmExp struct {
	Left, Right Pos
	Bracket     bool
	Unsigned    bool

	X ArithmExpr
}

func (a *ArithmExp) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (a *ArithmExp) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ArithmCmd struct {
	Left, Right Pos
	Unsigned    bool

	X ArithmExpr
}

func (a *ArithmCmd) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (a *ArithmCmd) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ArithmExpr interface {
	Node
	arithmExprNode()
}

func (*BinaryArithm) arithmExprNode() { _ = "STUB: not implemented"; return }
func (*UnaryArithm) arithmExprNode()  { _ = "STUB: not implemented"; return }
func (*ParenArithm) arithmExprNode()  { _ = "STUB: not implemented"; return }
func (*FlagsArithm) arithmExprNode()  { _ = "STUB: not implemented"; return }
func (*Word) arithmExprNode()         { _ = "STUB: not implemented"; return }

type BinaryArithm struct {
	OpPos Pos
	Op    BinAritOperator
	X, Y  ArithmExpr
}

func (b *BinaryArithm) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (b *BinaryArithm) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type UnaryArithm struct {
	OpPos Pos
	Op    UnAritOperator
	Post  bool
	X     ArithmExpr
}

func (u *UnaryArithm) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (u *UnaryArithm) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ParenArithm struct {
	Lparen, Rparen Pos

	X ArithmExpr
}

func (p *ParenArithm) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (p *ParenArithm) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type FlagsArithm struct {
	Flags *Lit
	X     ArithmExpr
}

func (z *FlagsArithm) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (z *FlagsArithm) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type CaseClause struct {
	Case, In, Esac Pos
	Braces         bool

	Word  *Word
	Items []*CaseItem
	Last  []Comment
}

func (c *CaseClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *CaseClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type CaseItem struct {
	Op       CaseOperator
	OpPos    Pos
	Comments []Comment
	Patterns []*Word

	Stmts []*Stmt
	Last  []Comment
}

func (c *CaseItem) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *CaseItem) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type TestClause struct {
	Left, Right Pos

	X TestExpr
}

func (t *TestClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (t *TestClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type TestExpr interface {
	Node
	testExprNode()
}

func (*BinaryTest) testExprNode() { _ = "STUB: not implemented"; return }
func (*UnaryTest) testExprNode()  { _ = "STUB: not implemented"; return }
func (*ParenTest) testExprNode()  { _ = "STUB: not implemented"; return }
func (*Word) testExprNode()       { _ = "STUB: not implemented"; return }

type BinaryTest struct {
	OpPos Pos
	Op    BinTestOperator
	X, Y  TestExpr
}

func (b *BinaryTest) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (b *BinaryTest) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type UnaryTest struct {
	OpPos Pos
	Op    UnTestOperator
	X     TestExpr
}

func (u *UnaryTest) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (u *UnaryTest) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ParenTest struct {
	Lparen, Rparen Pos

	X TestExpr
}

func (p *ParenTest) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (p *ParenTest) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type DeclClause struct {
	Variant *Lit
	Args    []*Assign
}

func (d *DeclClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (d *DeclClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ArrayExpr struct {
	Lparen, Rparen Pos

	Elems []*ArrayElem
	Last  []Comment
}

func (a *ArrayExpr) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (a *ArrayExpr) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ArrayElem struct {
	Index    ArithmExpr
	Value    *Word
	Comments []Comment
}

func (a *ArrayElem) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (a *ArrayElem) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ExtGlob struct {
	OpPos   Pos
	Op      GlobOperator
	Pattern *Lit
}

func (e *ExtGlob) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (e *ExtGlob) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type ProcSubst struct {
	OpPos, Rparen Pos
	Op            ProcOperator

	Stmts []*Stmt
	Last  []Comment
}

func (s *ProcSubst) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (s *ProcSubst) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type TimeClause struct {
	Time        Pos
	PosixFormat bool
	Stmt        *Stmt
}

func (c *TimeClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *TimeClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type CoprocClause struct {
	Coproc Pos
	Name   *Word
	Stmt   *Stmt
}

func (c *CoprocClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (c *CoprocClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type LetClause struct {
	Let   Pos
	Exprs []ArithmExpr
}

func (l *LetClause) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (l *LetClause) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type BraceExp struct {
	Sequence bool
	Elems    []*Word
}

func (b *BraceExp) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func (b *BraceExp) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

type TestDecl struct {
	Position    Pos
	Description *Word
	Body        *Stmt
}

func (f *TestDecl) Pos() Pos { _ = "STUB: not implemented"; return *new(Pos) }
func (f *TestDecl) End() Pos { _ = "STUB: not implemented"; return *new(Pos) }

func wordLastEnd(ws []*Word) Pos { _ = "STUB: not implemented"; return *new(Pos) }
