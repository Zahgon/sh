//go:build !windows

package expand

func isWindowsErrPathNotFound(error) bool { _ = "STUB: not implemented"; return false }
