#ifndef AXIOM_LEXER_H
#define AXIOM_LEXER_H

#include <stddef.h>
#include "token.h"

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
	const char* source;
	size_t position;
	int row;
	int column;
}lexer_t;

void Lexer_Init(lexer_t* l, const char* source);
void Lexer_GetNextToken(lexer_t* l, token_t* token);

#ifdef __cplusplus
}
#endif

#endif

