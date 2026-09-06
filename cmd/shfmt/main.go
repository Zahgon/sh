package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"

	"golang.org/x/term"
	"mvdan.cc/editorconfig"

	"mvdan.cc/sh/v3/fileutil"
	"mvdan.cc/sh/v3/syntax"
)

type boolStringValue string

func (b *boolStringValue) Set(val string) error { _ = "STUB: not implemented"; return nil }

func (b *boolStringValue) String() string { _ = "STUB: not implemented"; return "" }

func (*boolStringValue) IsBoolFlag() bool { _ = "STUB: not implemented"; return false }

func boolStringVar(p *string, name string, value string, usage string) {
	_ = "STUB: not implemented"
	return
}

func langVariantVar(p *syntax.LangVariant, name string, value syntax.LangVariant, usage string) {
	_ = "STUB: not implemented"
	return
}

type multiFlag[T any] struct {
	short, long string
	val         T
}

func flagVal[T any](short, long string, val T, register func(*T, string, T, string)) *multiFlag[T] {
	_ = "STUB: not implemented"
	return nil
}

var (
	versionFlag = flagVal("", "version", false, flag.BoolVar)
	list        = flagVal("l", "list", "false", boolStringVar)
	write       = flagVal("w", "write", false, flag.BoolVar)
	diff        = flagVal("d", "diff", false, flag.BoolVar)
	applyIgnore = flagVal("", "apply-ignore", false, flag.BoolVar)
	detect      = flagVal("", "detect", "default", flag.StringVar)
	filename    = flagVal("", "filename", "", flag.StringVar)

	lang     = flagVal("ln", "language-dialect", syntax.LangAuto, langVariantVar)
	posix    = flagVal("p", "posix", false, flag.BoolVar)
	simplify = flagVal("s", "simplify", false, flag.BoolVar)

	expRecover = flagVal("", "exp.recover", 0, flag.IntVar)

	indent      = flagVal("i", "indent", 0, flag.UintVar)
	binNext     = flagVal("bn", "binary-next-line", false, flag.BoolVar)
	caseIndent  = flagVal("ci", "case-indent", false, flag.BoolVar)
	spaceRedirs = flagVal("sr", "space-redirects", false, flag.BoolVar)
	keepPadding = flagVal("kp", "keep-padding", false, flag.BoolVar)
	funcNext    = flagVal("fn", "func-next-line", false, flag.BoolVar)
	blockNext   = flagVal("bl", "block-next-line", false, flag.BoolVar)
	minify      = flagVal("mn", "minify", false, flag.BoolVar)

	find     = flagVal("f", "find", "false", boolStringVar)
	toJSON   = flagVal("tojson", "to-json", false, flag.BoolVar)
	fromJSON = flagVal("", "from-json", false, flag.BoolVar)

	useEditorConfig = true

	parser            *syntax.Parser
	printer           *syntax.Printer
	readBuf, writeBuf bytes.Buffer
	color             bool

	copyBuf = make([]byte, 32*1024)
)

func main() {
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, `usage: shfmt [flags] [path ...]

shfmt formats shell programs. If the only argument is a dash ('-') or no
arguments are given, standard input will be used. If a given path is a
directory, all shell scripts found under that directory will be used.

  --version  show version and exit

  -l[=0], --list[=0]  error with a list of files whose formatting differs from shfmt;
                      paths are separated by a newline or a null character if -l=0
  -w,     --write     write result to file instead of stdout
  -d,     --diff      error with a diff when the formatting differs
  --apply-ignore      always apply EditorConfig ignore rules
  --detect str        how to detect shell files when walking: default, exec, or all
  --filename str      provide a name for the standard input file

Parser options:

  -ln, --language-dialect str  bash/posix/mksh/bats/zsh, default "auto"
  -p,  --posix                 shorthand for -ln=posix
  -s,  --simplify              simplify the code

Printer options:

  -i,  --indent uint       0 for tabs (default), >0 for number of spaces
  -bn, --binary-next-line  binary ops like && and | may start a line
  -ci, --case-indent       switch cases will be indented
  -sr, --space-redirects   redirect operators will be followed by a space
  -kp, --keep-padding      keep column alignment paddings
  -fn, --func-next-line    function opening braces are placed on a separate line (deprecated; use -bl)
  -bl, --block-next-line   multi-line block opening tokens like '{', 'then', and 'do' are placed on a separate line
  -mn, --minify             minify the code to reduce its size (implies -s)

Utilities:

  -f[=0], --find[=0]  recursively find all shell files and print the paths;
                      paths are separated by a newline or a null character if -f=0
  --to-json           print syntax tree to stdout as a typed JSON
  --from-json         read syntax tree from stdin as a typed JSON

Formatting options can also be read from EditorConfig files; see 'man shfmt'
for a detailed description of the tool's behavior.
For more information and to report bugs, see https://github.com/mvdan/sh.
`)
	}
	flag.Parse()

	if versionFlag.val {
		version := "(unknown)"
		if info, ok := debug.ReadBuildInfo(); ok {
			mod := &info.Main
			if mod.Replace != nil {
				mod = mod.Replace
			}
			version = mod.Version
		}
		fmt.Println(version)
		return
	}
	if posix.val && lang.val != syntax.LangAuto {
		fmt.Fprintf(os.Stderr, "-p and -ln=lang cannot coexist\n")
		os.Exit(1)
	}
	if funcNext.val && blockNext.val {
		fmt.Fprintf(os.Stderr, "-fn and -bl cannot coexist; note that -fn is deprecated\n")
		os.Exit(1)
	}
	if list.val != "true" && list.val != "false" && list.val != "0" {
		fmt.Fprintf(os.Stderr, "only -l and -l=0 allowed\n")
		os.Exit(1)
	}
	if find.val != "true" && find.val != "false" && find.val != "0" {
		fmt.Fprintf(os.Stderr, "only -f and -f=0 allowed\n")
		os.Exit(1)
	}
	switch detect.val {
	case "default", "exec", "all":
	default:
		fmt.Fprintf(os.Stderr, "--detect only allows default, exec, or all\n")
		os.Exit(1)
	}
	simplify.val = simplify.val || minify.val
	flag.Visit(func(f *flag.Flag) {

		switch f.Name {
		case lang.short, lang.long,
			posix.short, posix.long,
			simplify.short, simplify.long,
			indent.short, indent.long,
			binNext.short, binNext.long,
			caseIndent.short, caseIndent.long,
			spaceRedirs.short, spaceRedirs.long,
			keepPadding.short, keepPadding.long,
			funcNext.short, funcNext.long,
			blockNext.short, blockNext.long,
			minify.short, minify.long:
			useEditorConfig = false
		}
	})
	parser = syntax.NewParser(syntax.KeepComments(true))
	printer = syntax.NewPrinter(syntax.Minify(minify.val))

	syntax.RecoverErrors(expRecover.val)(parser)

	if !useEditorConfig {
		if posix.val {

			lang.val = syntax.LangPOSIX
		}

		syntax.Indent(indent.val)(printer)
		syntax.BinaryNextLine(binNext.val)(printer)
		syntax.SwitchCaseIndent(caseIndent.val)(printer)
		syntax.SpaceRedirects(spaceRedirs.val)(printer)
		syntax.KeepPadding(keepPadding.val)(printer)
		syntax.FunctionNextLine(funcNext.val)(printer)
		syntax.BlockNextLine(blockNext.val)(printer)
	}

	if os.Getenv("FORCE_COLOR") != "" {
		color = true
	} else if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
	} else if term.IsTerminal(int(os.Stdout.Fd())) {
		color = true
	}

	if flag.NArg() == 0 || (flag.NArg() == 1 && flag.Arg(0) == "-") {
		name := "<standard input>"
		if toJSON.val {
			name = ""
		}
		if filename.val != "" {
			name = filename.val
		}
		if err := formatStdin(name); err != nil {
			if err != errFormattingDiffers {
				fmt.Fprintln(os.Stderr, err)
			}
			os.Exit(1)
		}
		return
	}
	if filename.val != "" {
		fmt.Fprintln(os.Stderr, "-filename can only be used with stdin")
		os.Exit(1)
	}
	if toJSON.val {
		fmt.Fprintln(os.Stderr, "--to-json can only be used with stdin")
		os.Exit(1)
	}
	if fromJSON.val {
		fmt.Fprintln(os.Stderr, "--from-json can only be used with stdin")
		os.Exit(1)
	}
	status := 0
	for _, path := range flag.Args() {
		explicit := true
		if err := filepath.WalkDir(path, func(path string, entry fs.DirEntry, err error) error {
			defer func() { explicit = false }()
			if err != nil {
				return err
			}
			if entry.IsDir() && vcsDir.MatchString(entry.Name()) {
				return filepath.SkipDir
			}

			if !explicit || applyIgnore.val {

				props, err := ecQuery.Find(path, []string{"shell"})
				if err != nil {
					return err
				}
				if props.Get("ignore") == "true" {
					if entry.IsDir() {
						return filepath.SkipDir
					} else {
						return nil
					}
				}
			}
			conf := fileutil.ConfIsScript

			if explicit && entry.Type()&fs.ModeSymlink != 0 {
				info, err := os.Stat(path)
				if err != nil {
					return err
				}
				entry = fs.FileInfoToDirEntry(info)
			}

			if !explicit || !entry.Type().IsRegular() || find.val != "false" {
				conf = fileutil.CouldBeScript2(entry)

				if conf == fileutil.ConfNotScript && entry.Type().IsRegular() && entry.Name()[0] != '.' {
					switch detect.val {
					case "exec":
						info, err := entry.Info()
						if err != nil {
							return err
						}
						if info.Mode()&0o111 != 0 {
							conf = fileutil.ConfIfShebang
						}
					case "all":
						conf = fileutil.ConfIfShebang
					}
				}
				if conf == fileutil.ConfNotScript {
					return nil
				}
			}
			err = formatPath(path, conf == fileutil.ConfIfShebang)
			if err == errFormattingDiffers {
				status = 1
				err = nil
			} else if err != nil {
				fmt.Fprintln(os.Stderr, err)
				status = 1
			}
			return nil
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
		}
	}
	os.Exit(status)
}

var vcsDir = regexp.MustCompile(`^\.(git|svn|hg)$`)

var errFormattingDiffers = fmt.Errorf("")

func formatStdin(name string) error { _ = "STUB: not implemented"; return nil }

func langFromFilename(name string) syntax.LangVariant {
	_ = "STUB: not implemented"
	return *new(syntax.LangVariant)
}

var ecQuery = editorconfig.Query{
	FileCache:   make(map[string]*editorconfig.File),
	RegexpCache: make(map[string]*regexp.Regexp),
}

func propsOptions(lang syntax.LangVariant, props editorconfig.Section) (_ syntax.LangVariant, validLang bool) {
	_ = "STUB: not implemented"
	return *new(syntax.LangVariant), false
}

func formatPath(path string, checkShebang bool) error { _ = "STUB: not implemented"; return nil }

func editorConfigLangs(l syntax.LangVariant) []string { _ = "STUB: not implemented"; return nil }

func formatBytes(src []byte, path string, fileLang syntax.LangVariant) error {
	_ = "STUB: not implemented"
	return nil
}

const (
	terminalGreen = "\u001b[32m"
	terminalRed   = "\u001b[31m"
	terminalCyan  = "\u001b[36m"
	terminalReset = "\u001b[0m"
	terminalBold  = "\u001b[1m"
)
