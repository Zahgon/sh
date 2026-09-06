package expand

import (
	"io"
	"io/fs"
	"iter"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

type Config struct {
	Env Environ

	CmdSubst func(io.Writer, *syntax.CmdSubst) error

	ProcSubst func(*syntax.ProcSubst) (string, error)

	ReadDir func(string) ([]fs.FileInfo, error)

	ReadDir2 func(string) ([]fs.DirEntry, error)

	GlobStar bool

	DotGlob bool

	NoCaseGlob bool

	NullGlob bool

	NoUnset bool

	ExtGlob bool

	bufferAlloc strings.Builder
	fieldAlloc  [4]fieldPart
	fieldsAlloc [4][]fieldPart

	ifs string

	curParam *syntax.ParamExp
}

type UnexpectedCommandError struct {
	Node *syntax.CmdSubst
}

func (u UnexpectedCommandError) Error() string { _ = "STUB: not implemented"; return "" }

var zeroConfig = &Config{}

func prepareConfig(cfg *Config) *Config { _ = "STUB: not implemented"; return nil }

func (cfg *Config) ifsRune(r rune) bool { _ = "STUB: not implemented"; return false }

func (cfg *Config) ifsWhitespace(r rune) bool { _ = "STUB: not implemented"; return false }

func (cfg *Config) ifsJoin(strs []string) string { _ = "STUB: not implemented"; return "" }

func (cfg *Config) strBuilder() *strings.Builder { _ = "STUB: not implemented"; return nil }

func (cfg *Config) envGet(name string) string { _ = "STUB: not implemented"; return "" }

func (cfg *Config) envSet(name, value string) error { _ = "STUB: not implemented"; return nil }

func Literal(cfg *Config, word *syntax.Word) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func Document(cfg *Config, word *syntax.Word) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func Pattern(cfg *Config, word *syntax.Word) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func Format(cfg *Config, format string, args []string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func formatInto(sb *strings.Builder, format string, args []string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (cfg *Config) fieldJoin(parts []fieldPart) string { _ = "STUB: not implemented"; return "" }

func (cfg *Config) escapedGlobField(parts []fieldPart) (escaped string, glob bool) {
	_ = "STUB: not implemented"
	return "", false
}

func Fields(cfg *Config, words ...*syntax.Word) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func FieldsSeq(cfg *Config, words ...*syntax.Word) iter.Seq2[string, error] {
	_ = "STUB: not implemented"
	return nil
}

type fieldPart struct {
	val   string
	quote quoteLevel
}

type quoteLevel uint

const (
	quoteNone quoteLevel = iota
	quoteDouble
	quoteHeredoc
	quoteSingle
)

func (cfg *Config) wordField(wps []syntax.WordPart, ql quoteLevel) ([]fieldPart, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (cfg *Config) cmdSubst(cs *syntax.CmdSubst) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (cfg *Config) wordFields(wps []syntax.WordPart) ([][]fieldPart, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (cfg *Config) listElems(pe *syntax.ParamExp) (elems []string, star, ok bool) {
	_ = "STUB: not implemented"
	return nil, false, false
}

func (cfg *Config) unquotedElemFields(pe *syntax.ParamExp) ([]string, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (cfg *Config) quotedElemFields(pe *syntax.ParamExp) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (cfg *Config) sliceElems(pe *syntax.ParamExp, elems []string, indexes []int, positional bool) []string {
	_ = "STUB: not implemented"
	return nil
}

func (cfg *Config) expandUser(field string, moreFields bool) (prefix, rest string) {
	_ = "STUB: not implemented"
	return "", ""
}

func findAllIndex(pat, name string, n int) [][]int { _ = "STUB: not implemented"; return nil }

var (
	rxGlobStar        = regexp.MustCompile(`^[^/.][^/]*$`)
	rxGlobStarDotGlob = regexp.MustCompile(`^[^/]*$`)
)

func pathJoin2(elem1, elem2 string) string { _ = "STUB: not implemented"; return "" }

func pathSplit(path string) []string { _ = "STUB: not implemented"; return nil }

func (cfg *Config) glob(base, pat string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (cfg *Config) globDir(base, dir string, matcher func(string) bool, wantDir bool, matches []string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ReadFields(cfg *Config, s string, n int, raw bool) []string {
	_ = "STUB: not implemented"
	return nil
}
