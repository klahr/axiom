package ax

type TokenType string

const (
	COLON    TokenType = ":"
	COMMA    TokenType = ","
	DOT      TokenType = "."
	EOF      TokenType = "EOF"
	FLOAT    TokenType = "FLOAT"
	FN       TokenType = "FN"
	IDENT    TokenType = "IDENT"
	ILLEGAL  TokenType = "ILLEGAL"
	INLINE_C TokenType = "INLINE_C"
	LBRACE   TokenType = "{"
	LPAREN   TokenType = "("
	RBRACE   TokenType = "}"
	RPAREN   TokenType = ")"
	USE      TokenType = "USE"
)

type Token struct {
	Type    TokenType
	Literal string
}
