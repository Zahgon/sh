package syntax

type QuoteError struct {
	ByteOffset int
	Message    string
}

func (e QuoteError) Error() string { _ = "STUB: not implemented"; return "" }

const (
	quoteErrNull  = "shell strings cannot contain null bytes"
	quoteErrPOSIX = "POSIX shell lacks escape sequences"
	quoteErrRange = "rune out of range"
	quoteErrMksh  = "mksh cannot escape codepoints above 16 bits"
)

func Quote(s string, lang LangVariant) (string, error) { _ = "STUB: not implemented"; return "", nil }

func isHex(r rune) bool { _ = "STUB: not implemented"; return false }
