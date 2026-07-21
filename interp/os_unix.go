//go:build unix

package interp

import (
	"context"
	"syscall"

	"mvdan.cc/sh/v3/syntax"
)

func mkfifo(path string, mode uint32) error { _ = "STUB: not implemented"; return nil }

func (r *Runner) access(ctx context.Context, path string, mode uint32) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Runner) unTestOwnOrGrp(ctx context.Context, op syntax.UnTestOperator, x string) bool {
	_ = "STUB: not implemented"
	return false
}

type waitStatus = syscall.WaitStatus
