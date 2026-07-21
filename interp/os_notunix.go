//go:build !unix

package interp

import (
	"context"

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

type waitStatus struct{}

func (waitStatus) Signaled() bool { _ = "STUB: not implemented"; return false }
func (waitStatus) Signal() int    { _ = "STUB: not implemented"; return 0 }
