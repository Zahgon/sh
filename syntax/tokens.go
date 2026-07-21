package syntax

//go:generate go tool stringer -type token -linecomment -trimprefix _
//go:generate go run gen_token_parse.go

type token uint32

const (
	illegalTok token = iota

	_EOF
	_Newl
	_Lit
	_LitWord
	_LitRedir

	_realTokenBoundary

	sglQuote
	dblQuote
	bckQuote

	and
	andAnd
	orOr
	or
	orAnd
	andPipe
	andBang

	dollar
	dollSglQuote
	dollDblQuote
	dollBrace
	dollBrack
	dollParen
	dollDblParen
	leftBrace
	leftBrack
	dblLeftBrack
	leftParen
	dblLeftParen

	rightBrace
	rightBrack
	dblRightBrack
	rightParen
	dblRightParen
	semicolon

	dblSemicolon
	semiAnd
	dblSemiAnd
	semiOr

	exclMark
	tilde
	addAdd
	subSub
	star
	power
	equal
	nequal
	lequal
	gequal

	addAssgn
	subAssgn
	mulAssgn
	quoAssgn
	remAssgn
	andAssgn
	orAssgn
	xorAssgn
	shlAssgn
	shrAssgn
	andBoolAssgn
	orBoolAssgn
	xorBoolAssgn
	powAssgn

	rdrOut
	appOut
	rdrIn
	rdrInOut
	dplIn
	dplOut
	rdrClob
	appClob
	hdoc
	dashHdoc
	wordHdoc
	rdrAll
	rdrAllClob
	appAll
	appAllClob

	cmdIn
	assgnParen
	cmdOut

	plus
	colPlus
	minus
	colMinus
	quest
	colQuest
	assgn
	colAssgn
	perc
	dblPerc
	hash
	dblHash
	colHash
	colPipe
	colStar
	caret
	dblCaret
	comma
	dblComma
	at
	slash
	dblSlash
	period
	colon

	tsExists
	tsRegFile
	tsDirect
	tsCharSp
	tsBlckSp
	tsNmPipe
	tsSocket
	tsSmbLink
	tsSticky
	tsGIDSet
	tsUIDSet
	tsGrpOwn
	tsUsrOwn
	tsModif
	tsRead
	tsWrite
	tsExec
	tsNoEmpty
	tsFdTerm
	tsEmpStr
	tsNempStr
	tsOptSet
	tsVarSet
	tsRefVar

	tsReMatch
	tsNewer
	tsOlder
	tsDevIno
	tsEql
	tsNeq
	tsLeq
	tsGeq
	tsLss
	tsGtr

	globQuest
	globStar
	globPlus
	globAt
	globExcl
)

func (t token) isLit() bool { _ = "STUB: not implemented"; return false }

type RedirOperator token

const (
	RdrOut = RedirOperator(rdrOut) + iota
	AppOut
	RdrIn
	RdrInOut
	DplIn
	DplOut
	RdrClob
	AppClob
	Hdoc
	DashHdoc
	WordHdoc
	RdrAll
	RdrAllClob
	AppAll
	AppAllClob

	//go:fix inline
	ClbOut = RdrClob
)

type ProcOperator token

const (
	CmdIn = ProcOperator(cmdIn) + iota
	CmdInTemp
	CmdOut
)

type GlobOperator token

const (
	GlobZeroOrOne = GlobOperator(globQuest) + iota
	GlobZeroOrMore
	GlobOneOrMore
	GlobOne
	GlobExcept
)

type BinCmdOperator token

const (
	AndStmt = BinCmdOperator(andAnd) + iota
	OrStmt
	Pipe
	PipeAll
)

type CaseOperator token

const (
	Break = CaseOperator(dblSemicolon) + iota
	Fallthrough
	Resume
	ResumeKorn
)

type ParNamesOperator token

const (
	NamesPrefix      = ParNamesOperator(star)
	NamesPrefixWords = ParNamesOperator(at)
)

type ParExpOperator token

const (
	AlternateUnset = ParExpOperator(plus) + iota
	AlternateUnsetOrNull
	DefaultUnset
	DefaultUnsetOrNull
	ErrorUnset
	ErrorUnsetOrNull
	AssignUnset
	AssignUnsetOrNull
	RemSmallSuffix
	RemLargeSuffix
	RemSmallPrefix
	RemLargePrefix
	MatchEmpty
	ArrayExclude
	ArrayIntersect
	UpperFirst
	UpperAll
	LowerFirst
	LowerAll
	OtherParamOps
)

type UnAritOperator token

const (
	Not = UnAritOperator(exclMark) + iota
	BitNegation
	Inc
	Dec
	Plus  = UnAritOperator(plus)
	Minus = UnAritOperator(minus)
)

type BinAritOperator token

const (
	Add = BinAritOperator(plus)
	Sub = BinAritOperator(minus)
	Mul = BinAritOperator(star)
	Quo = BinAritOperator(slash)
	Rem = BinAritOperator(perc)
	Pow = BinAritOperator(power)
	Eql = BinAritOperator(equal)
	Gtr = BinAritOperator(rdrOut)
	Lss = BinAritOperator(rdrIn)
	Neq = BinAritOperator(nequal)
	Leq = BinAritOperator(lequal)
	Geq = BinAritOperator(gequal)
	And = BinAritOperator(and)
	Or  = BinAritOperator(or)
	Xor = BinAritOperator(caret)
	Shr = BinAritOperator(appOut)
	Shl = BinAritOperator(hdoc)

	AndArit   = BinAritOperator(andAnd)
	OrArit    = BinAritOperator(orOr)
	XorBool   = BinAritOperator(dblCaret)
	Comma     = BinAritOperator(comma)
	TernQuest = BinAritOperator(quest)
	TernColon = BinAritOperator(colon)

	Assgn        = BinAritOperator(assgn)
	AddAssgn     = BinAritOperator(addAssgn)
	SubAssgn     = BinAritOperator(subAssgn)
	MulAssgn     = BinAritOperator(mulAssgn)
	QuoAssgn     = BinAritOperator(quoAssgn)
	RemAssgn     = BinAritOperator(remAssgn)
	AndAssgn     = BinAritOperator(andAssgn)
	OrAssgn      = BinAritOperator(orAssgn)
	XorAssgn     = BinAritOperator(xorAssgn)
	ShlAssgn     = BinAritOperator(shlAssgn)
	ShrAssgn     = BinAritOperator(shrAssgn)
	AndBoolAssgn = BinAritOperator(andBoolAssgn)
	OrBoolAssgn  = BinAritOperator(orBoolAssgn)
	XorBoolAssgn = BinAritOperator(xorBoolAssgn)
	PowAssgn     = BinAritOperator(powAssgn)
)

type UnTestOperator token

const (
	TsExists = UnTestOperator(tsExists) + iota
	TsRegFile
	TsDirect
	TsCharSp
	TsBlckSp
	TsNmPipe
	TsSocket
	TsSmbLink
	TsSticky
	TsGIDSet
	TsUIDSet
	TsGrpOwn
	TsUsrOwn
	TsModif
	TsRead
	TsWrite
	TsExec
	TsNoEmpty
	TsFdTerm
	TsEmpStr
	TsNempStr
	TsOptSet
	TsVarSet
	TsRefVar
	TsNot   = UnTestOperator(exclMark)
	TsParen = UnTestOperator(leftParen)
)

type BinTestOperator token

const (
	TsReMatch = BinTestOperator(tsReMatch) + iota
	TsNewer
	TsOlder
	TsDevIno
	TsEql
	TsNeq
	TsLeq
	TsGeq
	TsLss
	TsGtr
	AndTest      = BinTestOperator(andAnd)
	OrTest       = BinTestOperator(orOr)
	TsMatchShort = BinTestOperator(assgn)
	TsMatch      = BinTestOperator(equal)
	TsNoMatch    = BinTestOperator(nequal)
	TsBefore     = BinTestOperator(rdrIn)
	TsAfter      = BinTestOperator(rdrOut)
)

func (o RedirOperator) String() string    { _ = "STUB: not implemented"; return "" }
func (o ProcOperator) String() string     { _ = "STUB: not implemented"; return "" }
func (o GlobOperator) String() string     { _ = "STUB: not implemented"; return "" }
func (o BinCmdOperator) String() string   { _ = "STUB: not implemented"; return "" }
func (o CaseOperator) String() string     { _ = "STUB: not implemented"; return "" }
func (o ParNamesOperator) String() string { _ = "STUB: not implemented"; return "" }
func (o ParExpOperator) String() string   { _ = "STUB: not implemented"; return "" }
func (o UnAritOperator) String() string   { _ = "STUB: not implemented"; return "" }
func (o BinAritOperator) String() string  { _ = "STUB: not implemented"; return "" }
func (o UnTestOperator) String() string   { _ = "STUB: not implemented"; return "" }
func (o BinTestOperator) String() string  { _ = "STUB: not implemented"; return "" }
