package shell

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func Split(s string) ([]string, error) { _ = "STUB: not implemented"; return nil, nil }

func unquoteParts(sb *strings.Builder, src string, parts []syntax.WordPart, dblQuoted bool) {
	_ = "STUB: not implemented"
	return
}

func unescape(sb *strings.Builder, s string, dblQuoted bool) { _ = "STUB: not implemented"; return }

func Join(args ...string) (string, error) { _ = "STUB: not implemented"; return "", nil }
