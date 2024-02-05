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
	Module,
	Function
};

typedef struct {
	enum token_type type;
	char name[128];
	double number;
	int row;
	int column;	
}token_t;

#endif

