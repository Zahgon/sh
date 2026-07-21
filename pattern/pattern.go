package pattern

import (
	"strings"
)

type Mode uint

type SyntaxError struct {
	msg string
	err error
}

func (e SyntaxError) Error() string { _ = "STUB: not implemented"; return "" }

func (e SyntaxError) Unwrap() error { _ = "STUB: not implemented"; return nil }

type NegExtGlobGroup struct {
	Start, End int
}

type NegExtGlobError struct {
	Groups []NegExtGlobGroup
}

func (e *NegExtGlobError) Error() string { _ = "STUB: not implemented"; return "" }

const (
	Shortest Mode = 1 << iota
	Filenames
	EntireString
	NoGlobCase
	NoGlobStar
	GlobLeadingDot
	ExtendedOperators
)

func Regexp(pat string, mode Mode) (string, error) { _ = "STUB: not implemented"; return "", nil }

type stringLexer struct {
	s string
	i int
}

func (sl *stringLexer) next() rune { _ = "STUB: not implemented"; return 0 }

func (sl *stringLexer) last() rune { _ = "STUB: not implemented"; return 0 }

func (sl *stringLexer) peekNext() rune { _ = "STUB: not implemented"; return 0 }

func (sl *stringLexer) peekRest() string { _ = "STUB: not implemented"; return "" }

func regexpNext(sb *strings.Builder, sl *stringLexer, mode Mode) error {
	_ = "STUB: not implemented"
	return nil
}

func charClass(s string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func HasMeta(pat string, mode Mode) bool { _ = "STUB: not implemented"; return false }

func QuoteMeta(pat string, mode Mode) string { _ = "STUB: not implemented"; return "" }
