package syntax

func (p *Parser) arithmExpr(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprComma(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprAssign(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprTernary(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprLor(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprLand(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprBor(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprBxor(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprBand(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprEquality(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprComparison(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprShift(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprAddition(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprMultiplication(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprPower(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprUnary(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) arithmExprValue(compact bool) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) nextArith(compact bool) bool { _ = "STUB: not implemented"; return false }

func (p *Parser) nextArithOp(compact bool) { _ = "STUB: not implemented"; return }

func (p *Parser) arithmExprBinary(compact bool, nextOp func(bool) ArithmExpr, operators ...BinAritOperator) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func isArithName(left ArithmExpr) bool { _ = "STUB: not implemented"; return false }

func (p *Parser) followArithm(ftok token, fpos Pos) ArithmExpr {
	_ = "STUB: not implemented"
	return *new(ArithmExpr)
}

func (p *Parser) peekArithmEnd() bool { _ = "STUB: not implemented"; return false }

func (p *Parser) arithmMatchingErr(pos Pos, left, right token) { _ = "STUB: not implemented"; return }

func (p *Parser) matchedArithm(lpos Pos, left, right token) { _ = "STUB: not implemented"; return }

func (p *Parser) arithmEnd(ltok token, lpos Pos, old saveState) Pos {
	_ = "STUB: not implemented"
	return *new(Pos)
}
