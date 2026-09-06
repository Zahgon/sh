package expand

import (
	"mvdan.cc/sh/v3/syntax"
)

func Arithm(cfg *Config, expr syntax.ArithmExpr) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func oneIf(b bool) int { _ = "STUB: not implemented"; return 0 }

func atoi(s string) int64 { _ = "STUB: not implemented"; return 0 }

func atoiLargeBase(s string, base int64) int64 { _ = "STUB: not implemented"; return 0 }

func (cfg *Config) assgnArit(b *syntax.BinaryArithm) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func intPow(a, b int) int { _ = "STUB: not implemented"; return 0 }

func binArit(op syntax.BinAritOperator, x, y int) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
