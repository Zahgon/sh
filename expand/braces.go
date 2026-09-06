package expand

import (
	"iter"

	"mvdan.cc/sh/v3/syntax"
)

func Braces(word *syntax.Word) []*syntax.Word { _ = "STUB: not implemented"; return nil }

func BracesSeq(cfg *Config, word *syntax.Word) iter.Seq2[*syntax.Word, error] {
	_ = "STUB: not implemented"
	return nil
}

func bracesSeqRec(word *syntax.Word, yield func(*syntax.Word) bool) bool {
	_ = "STUB: not implemented"
	return false
}

func hasLeadingZeros(s string) bool { _ = "STUB: not implemented"; return false }
