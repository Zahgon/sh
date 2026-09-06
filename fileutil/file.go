package fileutil

import (
	"io/fs"
	"regexp"
)

var (
	shebangRe = regexp.MustCompile(`^#![ \t]*/(usr/)?bin/(env[ \t]+)?(sh|dash|bash|mksh|bats|zsh)(\s|$)`)
	extRe     = regexp.MustCompile(`\.(sh|bash|mksh|bats|zsh)$`)
)

func HasShebang(bs []byte) bool { _ = "STUB: not implemented"; return false }

func Shebang(bs []byte) string { _ = "STUB: not implemented"; return "" }

type ScriptConfidence int

const (
	ConfNotScript ScriptConfidence = iota

	ConfIfShebang

	ConfIsScript
)

func CouldBeScript(info fs.FileInfo) ScriptConfidence {
	_ = "STUB: not implemented"
	return *new(ScriptConfidence)
}

func CouldBeScript2(entry fs.DirEntry) ScriptConfidence {
	_ = "STUB: not implemented"
	return *new(ScriptConfidence)
}
