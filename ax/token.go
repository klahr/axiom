package ax

type TokenType string

const (
	COMMA   TokenType = ","
	DOT     TokenType = "."
	EOF     TokenType = "EOF"
	FLOAT   TokenType = "FLOAT"
	FN      TokenType = "FN"
	IDENT   TokenType = "IDENT"
	ILLEGAL TokenType = "ILLEGAL"
	LBRACE  TokenType = "{"
	LPAREN  TokenType = "("
	RBRACE  TokenType = "}"
	RPAREN  TokenType = ")"
	USE     TokenType = "USE"
)

type Token struct {
	Type    TokenType
	Literal string
}
