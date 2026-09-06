package syntax

func Simplify(n Node) bool { _ = "STUB: not implemented"; return false }

type simplifier struct {
	modified bool

	keepParams map[ArithmExpr]bool
}

func (s *simplifier) markIndex(expr ArithmExpr) { _ = "STUB: not implemented"; return }

func (s *simplifier) visit(node Node) { _ = "STUB: not implemented"; return }

func (s *simplifier) simplifyWord(wps []WordPart) []WordPart { _ = "STUB: not implemented"; return nil }

func (s *simplifier) removeParensArithm(x ArithmExpr) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (s *simplifier) inlineSimpleParams(x ArithmExpr) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (s *simplifier) inlineSubshell(stmts []*Stmt) []*Stmt { _ = "STUB: not implemented"; return nil }

func (s *simplifier) unquoteParams(x TestExpr) TestExpr {
	_ = "STUB: not implemented"
	return *new(TestExpr)
}

func (s *simplifier) removeParensTest(x TestExpr) TestExpr {
	_ = "STUB: not implemented"
	return *new(TestExpr)
}

func (s *simplifier) removeNegateTest(x TestExpr) TestExpr {
	_ = "STUB: not implemented"
	return *new(TestExpr)
}
