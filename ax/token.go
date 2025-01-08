package ax

type TokenType string

const (
	COLON    TokenType = ":"
	COMMA    TokenType = ","
	CONST    TokenType = "CONST"
	DOT      TokenType = "."
	EOF      TokenType = "EOF"
	EQUALS   TokenType = "="
	FLOAT    TokenType = "FLOAT"
	FN       TokenType = "FN"
	IDENT    TokenType = "IDENT"
	ILLEGAL  TokenType = "ILLEGAL"
	INLINE_C TokenType = "INLINE_C"
	JMP      TokenType = "JMP"
	LBRACE   TokenType = "{"
	LPAREN   TokenType = "("
	NEW_LINE TokenType = "NEW_LINE"
	RBRACE   TokenType = "}"
	RPAREN   TokenType = ")"
	USE      TokenType = "USE"
)

type Token struct {
	Type    TokenType
	Literal string
}
