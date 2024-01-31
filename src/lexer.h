#ifndef LEXER_H
#define LEXER_H

#include <stddef.h>
#include "token.h"

typedef struct {
	const char* source;
	size_t position;
}lexer_t;

void Lexer_Init(lexer_t* l, const char* source);
void Lexer_GetNextToken(lexer_t* l, token_t* token);

#endif

