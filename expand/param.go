package expand

import (
	"mvdan.cc/sh/v3/syntax"
)

func nodeLit(node syntax.Node) string { _ = "STUB: not implemented"; return "" }

type UnsetParameterError struct {
	Node    *syntax.ParamExp
	Message string
}

func (u UnsetParameterError) Error() string { _ = "STUB: not implemented"; return "" }

func overridingUnset(pe *syntax.ParamExp) bool { _ = "STUB: not implemented"; return false }

func (cfg *Config) paramExp(pe *syntax.ParamExp) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func removePattern(str, pat string, fromEnd, shortest bool) string {
	_ = "STUB: not implemented"
	return ""
}

func (cfg *Config) varInd(vr Variable, idx syntax.ArithmExpr) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (cfg *Config) namesByPrefix(prefix string) []string { _ = "STUB: not implemented"; return nil }
