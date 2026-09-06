package typedjson

import (
	"encoding"
	"io"
	"reflect"

	"mvdan.cc/sh/v3/syntax"
)

func Encode(w io.Writer, node syntax.Node) error { _ = "STUB: not implemented"; return nil }

type EncodeOptions struct {
	Indent string
}

func (opts EncodeOptions) Encode(w io.Writer, node syntax.Node) error {
	_ = "STUB: not implemented"
	return nil
}

func encodeValue(val reflect.Value) (reflect.Value, string) {
	_ = "STUB: not implemented"
	return *new(reflect.Value), ""
}

var (
	noValue reflect.Value

	anyType         = reflect.TypeFor[any]()
	anySliceType    = reflect.TypeFor[[]any]()
	posType         = reflect.TypeFor[syntax.Pos]()
	exportedPosType = reflect.TypeFor[*exportedPos]()

	typeField = reflect.StructField{
		Name: "Type",
		Type: reflect.TypeFor[string](),
		Tag:  `json:",omitempty"`,
	}
	posField = reflect.StructField{
		Name: "Pos",
		Type: exportedPosType,
		Tag:  `json:",omitempty"`,
	}
	endField = reflect.StructField{
		Name: "End",
		Type: exportedPosType,
		Tag:  `json:",omitempty"`,
	}
)

type exportedPos struct {
	Offset, Line, Col uint
}

func encodePos(encPtr reflect.Value, val syntax.Pos) { _ = "STUB: not implemented"; return }

var posFieldNames = [...]string{"Offset", "Line", "Col"}

func decodePos(val reflect.Value, enc any) error { _ = "STUB: not implemented"; return nil }

func jsonUint(num float64) (uint64, bool) { _ = "STUB: not implemented"; return 0, false }

func jsonTypeName(enc any) string { _ = "STUB: not implemented"; return "" }

func Decode(r io.Reader) (syntax.Node, error) {
	_ = "STUB: not implemented"
	return *new(syntax.Node), nil
}

type DecodeOptions struct {
}

func (opts DecodeOptions) Decode(r io.Reader) (syntax.Node, error) {
	_ = "STUB: not implemented"
	return *new(syntax.Node), nil
}

var nodeByName = map[string]reflect.Type{
	"File":     reflect.TypeFor[syntax.File](),
	"Comment":  reflect.TypeFor[syntax.Comment](),
	"Stmt":     reflect.TypeFor[syntax.Stmt](),
	"Assign":   reflect.TypeFor[syntax.Assign](),
	"Redirect": reflect.TypeFor[syntax.Redirect](),
	"Word":     reflect.TypeFor[syntax.Word](),

	"Lit":       reflect.TypeFor[syntax.Lit](),
	"SglQuoted": reflect.TypeFor[syntax.SglQuoted](),
	"DblQuoted": reflect.TypeFor[syntax.DblQuoted](),
	"ParamExp":  reflect.TypeFor[syntax.ParamExp](),
	"CmdSubst":  reflect.TypeFor[syntax.CmdSubst](),
	"CallExpr":  reflect.TypeFor[syntax.CallExpr](),
	"ArithmExp": reflect.TypeFor[syntax.ArithmExp](),
	"ProcSubst": reflect.TypeFor[syntax.ProcSubst](),
	"ExtGlob":   reflect.TypeFor[syntax.ExtGlob](),
	"BraceExp":  reflect.TypeFor[syntax.BraceExp](),

	"ArithmCmd":    reflect.TypeFor[syntax.ArithmCmd](),
	"BinaryCmd":    reflect.TypeFor[syntax.BinaryCmd](),
	"IfClause":     reflect.TypeFor[syntax.IfClause](),
	"ForClause":    reflect.TypeFor[syntax.ForClause](),
	"WhileClause":  reflect.TypeFor[syntax.WhileClause](),
	"CaseClause":   reflect.TypeFor[syntax.CaseClause](),
	"Block":        reflect.TypeFor[syntax.Block](),
	"Subshell":     reflect.TypeFor[syntax.Subshell](),
	"FuncDecl":     reflect.TypeFor[syntax.FuncDecl](),
	"TestClause":   reflect.TypeFor[syntax.TestClause](),
	"DeclClause":   reflect.TypeFor[syntax.DeclClause](),
	"LetClause":    reflect.TypeFor[syntax.LetClause](),
	"TimeClause":   reflect.TypeFor[syntax.TimeClause](),
	"CoprocClause": reflect.TypeFor[syntax.CoprocClause](),
	"TestDecl":     reflect.TypeFor[syntax.TestDecl](),

	"UnaryArithm":  reflect.TypeFor[syntax.UnaryArithm](),
	"BinaryArithm": reflect.TypeFor[syntax.BinaryArithm](),
	"ParenArithm":  reflect.TypeFor[syntax.ParenArithm](),
	"FlagsArithm":  reflect.TypeFor[syntax.FlagsArithm](),

	"UnaryTest":  reflect.TypeFor[syntax.UnaryTest](),
	"BinaryTest": reflect.TypeFor[syntax.BinaryTest](),
	"ParenTest":  reflect.TypeFor[syntax.ParenTest](),

	"WordIter":   reflect.TypeFor[syntax.WordIter](),
	"CStyleLoop": reflect.TypeFor[syntax.CStyleLoop](),
	"CaseItem":   reflect.TypeFor[syntax.CaseItem](),
	"ArrayExpr":  reflect.TypeFor[syntax.ArrayExpr](),
	"ArrayElem":  reflect.TypeFor[syntax.ArrayElem](),
}

func decodeValue(val reflect.Value, enc any) error { _ = "STUB: not implemented"; return nil }

func textUnmarshaler(val reflect.Value) (encoding.TextUnmarshaler, bool) {
	_ = "STUB: not implemented"
	return *new(encoding.TextUnmarshaler), false
}
