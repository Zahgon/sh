package expand

type Environ interface {
	Get(name string) Variable

	Each(func(name string, vr Variable) bool)
}

type WriteEnviron interface {
	Environ

	Set(name string, vr Variable) error
}

//go:generate go tool stringer -type=ValueKind

type ValueKind uint8

const (
	Unknown ValueKind = iota

	String

	NameRef

	Indexed

	Associative

	KeepValue

	Unset = Unknown
)

type Variable struct {
	Set bool

	Local    bool
	Exported bool
	ReadOnly bool

	Kind ValueKind

	Str  string
	List []string
	Map  map[string]string

	Indexes []int
}

func (v Variable) IsSet() bool { _ = "STUB: not implemented"; return false }

func (v Variable) Declared() bool { _ = "STUB: not implemented"; return false }

func (v Variable) Flags() string { _ = "STUB: not implemented"; return "" }

func (v Variable) String() string { _ = "STUB: not implemented"; return "" }

func (v Variable) indexedVal(i int) (string, bool) { _ = "STUB: not implemented"; return "", false }

func (v Variable) indexedKeys() []string { _ = "STUB: not implemented"; return nil }

const maxNameRefDepth = 100

func (v Variable) Resolve(env Environ) (string, Variable) {
	_ = "STUB: not implemented"
	return "", *new(Variable)
}

func FuncEnviron(fn func(string) string) Environ { _ = "STUB: not implemented"; return *new(Environ) }

type funcEnviron func(string) string

func (f funcEnviron) Get(name string) Variable { _ = "STUB: not implemented"; return *new(Variable) }

func (f funcEnviron) Each(func(name string, vr Variable) bool) { _ = "STUB: not implemented"; return }

func ListEnviron(pairs ...string) Environ { _ = "STUB: not implemented"; return *new(Environ) }

func listEnviron_(caseInsensitive bool, pairs ...string) Environ {
	_ = "STUB: not implemented"
	return *new(Environ)
}

type listEnviron struct {
	caseInsensitive bool
	pairs           []string
}

func (l listEnviron) compare(a, b string) int { _ = "STUB: not implemented"; return 0 }

func (l listEnviron) Get(name string) Variable { _ = "STUB: not implemented"; return *new(Variable) }

func (l listEnviron) Each(fn func(name string, vr Variable) bool) {
	_ = "STUB: not implemented"
	return
}
