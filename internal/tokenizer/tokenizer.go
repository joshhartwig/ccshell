package tokenizer

type TokenKind uint8

const (
	TokenWord TokenKind = iota
	TokenPipe
	TokenRedirectIn
	TokenRedirectOut
	TokenRedirectAppend
)

type Token struct {
	Kind  TokenKind
	Value string // Unquoted/unescaped value used during execution
	Start int    // rune index where token begins
	End   int    // rune index where token ends
}

// cat abc
