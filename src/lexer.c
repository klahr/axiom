#include "lexer.h"
#include <ctype.h>
#include <string.h>
#include <stdlib.h>

void Lexer_GetIdentifier(lexer_t* l, token_t* token) {
	const size_t length = strlen(l->source);
	char identifier[128] = { 0 };
	
	while (l->position < length && (isalnum(l->source[l->position]) || l->source[l->position] == '_')) {
		identifier[strlen(identifier)] = l->source[l->position];
		++l->position;
	}

	if (strcmp(identifier, "fn") == 0) {
		token->type = Function;
		strcpy(token->name, identifier);
		token->number = 0;
	} else if (strcmp(identifier, "push") == 0) {
		token->type = Keyword;
		strcpy(token->name, identifier);
		token->number = 0;
	} else if (strcmp(identifier, "use") == 0) {
		token->type = Module;
		strcpy(token->name, identifier);
		token->number = 0;
	} else if (strcmp(identifier, "write") == 0) {
		token->type = Keyword;
		strcpy(token->name, identifier);
		token->number = 0;
	} else {
		token->type = Identifier;
		strcpy(token->name, identifier);
		token->number = 0;
	}
}

void Lexer_GetNumber(lexer_t* l, token_t* token) {
	const size_t length = strlen(l->source);	
	char number[128] = { 0 };
	
	while (l->position < length && isdigit(l->source[l->position])) {
		number[strlen(number)] = l->source[l->position];
		++l->position;
		++l->column;
	}

	token->type = Number;
	strcpy(token->name, number);
	token->number = atof(number);
}

void Lexer_Init(lexer_t* l, const char* source) {
	l->source = source;
	l->position = 0;
	l->row = 1;
	l->column = 1;
}

void Lexer_GetNextToken(lexer_t* l, token_t* token) {
	const size_t length = strlen(l->source);	

	while (l->position < length && isspace(l->source[l->position])) {
		if (l->source[l->position] == '\n') {
			++l->row;
			l->column = 0;
		}
		++l->column;
		++l->position;
	}
	
	if (l->position >= length) {
		token->type = Eof;
		strcpy(token->name, "");
		token->number = 0;
		return;
	}

	char c = l->source[l->position];
	if (isalpha(c)) {
		token->row = l->row;
		token->column = l->column;
		Lexer_GetIdentifier(l, token);
		l->column += strlen(token->name);
		return;
	} else if (isdigit(c)) {
		token->row = l->row;
		token->column = l->column;
		Lexer_GetNumber(l, token);
		l->column += strlen(token->name);
		return;
	} else {
		token->row = l->row;
		token->column = l->column;
		++l->position;
		++l->column;
		switch (c) {
			case '{':
				token->type = LeftBrace;
				strcpy(token->name, "{");
				token->number = 0;
				return;
			case '}':
				token->type = RightBrace;
				strcpy(token->name, "}");
				token->number = 0;
				return;
			case '(':
				token->type = LeftParen;
				strcpy(token->name, "(");
				token->number = 0;
				return;
			case ')':
				token->type = RightParen;
				strcpy(token->name, ")");
				token->number = 0;
				return;
			case ',':
				token->type = Comma;
				strcpy(token->name, "comma");
				token->number = 0;
				return;
			case ';':
				token->type = EndOfLine;
				strcpy(token->name, ";");
				token->number = 0;
				return;
		}
	}
	token->type = Eof;
	strcpy(token->name, "");
	token->number = 0;
}

