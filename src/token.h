#ifndef TOKEN_H
#define TOKEN_H

enum token_type {
	Eof,
	Keyword,
	Identifier,
	Number,
	LeftParen,
	RightParen,
	LeftBrace,
	RightBrace,
	Comma,
	EndOfLine,
	Module
};

typedef struct {
	enum token_type type;
	char name[128];
	double number;
}token_t;

#endif

