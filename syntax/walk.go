package syntax

import (
	"io"
	"iter"
	"reflect"
)

func Walk(node Node, f func(Node) bool) { _ = "STUB: not implemented"; return }

func Preorder(node Node) iter.Seq[Node] { _ = "STUB: not implemented"; return nil }

type nilableNode interface {
	Node
	comparable
}

func walkNilable[N nilableNode](node N, f func(Node) bool) { _ = "STUB: not implemented"; return }

func walkList[N Node](list []N, f func(Node) bool) { _ = "STUB: not implemented"; return }

func walkComments(list []Comment, f func(Node) bool) { _ = "STUB: not implemented"; return }

func DebugPrint(w io.Writer, node Node) error { _ = "STUB: not implemented"; return nil }

type debugPrinter struct {
	out   io.Writer
	level int
	err   error
}

func (p *debugPrinter) printf(format string, args ...any) { _ = "STUB: not implemented"; return }

func (p *debugPrinter) newline() { _ = "STUB: not implemented"; return }

func (p *debugPrinter) print(x reflect.Value) { _ = "STUB: not implemented"; return }
