package ax

type TokenType string

const (
	COLON          TokenType = ":"
	COMMA          TokenType = ","
	CONST          TokenType = "CONST"
	DASH           TokenType = "-"
	DOT            TokenType = "."
	EOF            TokenType = "EOF"
	EQUALS         TokenType = "="
	FLOAT          TokenType = "FLOAT"
	FN             TokenType = "FN"
	IDENT          TokenType = "IDENT"
	ILLEGAL        TokenType = "ILLEGAL"
	INLINE_C       TokenType = "INLINE_C"
	INLINE_C_END   TokenType = "INLINE_C_END"
	INLINE_C_START TokenType = "INLINE_C_START"
	JE             TokenType = "JE"
	JG             TokenType = "JG"
	JGE            TokenType = "JGE"
	JGEZ           TokenType = "JGEZ"
	JL             TokenType = "JL"
	JLE            TokenType = "JLE"
	JLEZ           TokenType = "JLEZ"
	JMP            TokenType = "JMP"
	JNE            TokenType = "JNE"
	JNZ            TokenType = "JNZ"
	JZ             TokenType = "JZ"
	LBRACE         TokenType = "{"
	LPAREN         TokenType = "("
	NEW_LINE       TokenType = "NEW_LINE"
	RBRACE         TokenType = "}"
	RPAREN         TokenType = ")"
	STRING         TokenType = "STRING"
	USE            TokenType = "USE"
	RETURN         TokenType = "RETURN"
)

type Token struct {
	Type    TokenType
	Literal string
}
