package interp

import (
	"context"
	"os"

	"mvdan.cc/sh/v3/syntax"
)

func (r *Runner) bashTest(ctx context.Context, expr syntax.TestExpr, classic bool) string {
	_ = "STUB: not implemented"
	return ""
}

func (r *Runner) binTest(ctx context.Context, op syntax.BinTestOperator, x, y string) bool {
	_ = "STUB: not implemented"
	return false
}

func (r *Runner) statMode(ctx context.Context, name string, mode os.FileMode) bool {
	_ = "STUB: not implemented"
	return false
}

const (
	access_R_OK = 0x4
	access_W_OK = 0x2
	access_X_OK = 0x1
)

func (r *Runner) unTest(ctx context.Context, op syntax.UnTestOperator, x string) bool {
	_ = "STUB: not implemented"
	return false
}
