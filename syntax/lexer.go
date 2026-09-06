package syntax

import (
	"unicode/utf8"
)

func asciiLetter[T rune | byte](r T) bool { _ = "STUB: not implemented"; return false }

func asciiDigit[T rune | byte](r T) bool { _ = "STUB: not implemented"; return false }

func regOps(r rune) bool { _ = "STUB: not implemented"; return false }

func paramOps(r rune) bool { _ = "STUB: not implemented"; return false }

func arithmOps(r rune) bool { _ = "STUB: not implemented"; return false }

func bquoteEscaped(b byte) bool { _ = "STUB: not implemented"; return false }

const (
	runeEOF rune = utf8.MaxRune + 1
	escNewl rune = utf8.MaxRune + 2
)

func (p *Parser) rune() rune { _ = "STUB: not implemented"; return 0 }

func (p *Parser) fill() (n int) { _ = "STUB: not implemented"; return 0 }

func (p *Parser) nextKeepSpaces() { _ = "STUB: not implemented"; return }

func (p *Parser) next() { _ = "STUB: not implemented"; return }

func (p *Parser) extendedGlob() bool { _ = "STUB: not implemented"; return false }

func (p *Parser) peek() byte { _ = "STUB: not implemented"; return 0 }

func (p *Parser) peekTwo() (byte, byte) { _ = "STUB: not implemented"; return 0, 0 }

func (p *Parser) regToken(r rune) token { _ = "STUB: not implemented"; return *new(token) }

func (p *Parser) dqToken(r rune) token { _ = "STUB: not implemented"; return *new(token) }

func (p *Parser) paramToken(r rune) token { _ = "STUB: not implemented"; return *new(token) }

func (p *Parser) arithmToken(r rune) token { _ = "STUB: not implemented"; return *new(token) }

func (p *Parser) newLit(r rune) { _ = "STUB: not implemented"; return }

func (p *Parser) endLit() (s string) { _ = "STUB: not implemented"; return "" }

func (p *Parser) isLitRedir() bool { _ = "STUB: not implemented"; return false }

func positionalRuneParam[T rune | byte](r T) bool { _ = "STUB: not implemented"; return false }

func singleRuneParam[T rune | byte](r T) bool { _ = "STUB: not implemented"; return false }

func paramNameRune[T rune | byte](r T) bool { _ = "STUB: not implemented"; return false }

func paramNameStartRune[T rune | byte](r T) bool { _ = "STUB: not implemented"; return false }

func (p *Parser) advanceLitOther(r rune) { _ = "STUB: not implemented"; return }

func (p *Parser) zshNumRange() bool { _ = "STUB: not implemented"; return false }

func (p *Parser) advanceLitNone(r rune) { _ = "STUB: not implemented"; return }

func (p *Parser) advanceLitDquote(r rune) { _ = "STUB: not implemented"; return }

func (p *Parser) advanceLitHdoc(r rune) { _ = "STUB: not implemented"; return }

func (p *Parser) quotedHdocWord() *Word { _ = "STUB: not implemented"; return nil }

func (p *Parser) advanceLitRe(r rune) { _ = "STUB: not implemented"; return }

func testUnaryOp(val string) UnTestOperator { _ = "STUB: not implemented"; return *new(UnTestOperator) }

func testBinaryOp(val string) BinTestOperator {
	_ = "STUB: not implemented"
	return *new(BinTestOperator)
}
