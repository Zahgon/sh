//go:build unix

package interp

import (
	"context"
	"syscall"

	"mvdan.cc/sh/v3/syntax"
)

func mkfifo(path string, mode uint32) error { _ = "STUB: not implemented"; return nil }

func defaultAccess(ctx context.Context, path string, mode AccessMode) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Runner) unTestOwnOrGrp(ctx context.Context, op syntax.UnTestOperator, x string) bool {
	_ = "STUB: not implemented"
	return false
}

type waitStatus = syscall.WaitStatus

func isENOEXEC(err error) bool { _ = "STUB: not implemented"; return false }

func isETXTBSY(err error) bool { _ = "STUB: not implemented"; return false }
