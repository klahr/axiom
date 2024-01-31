#include "lexer.h"
#include <stdio.h>

const char* src = 
"fn main {"
"	push (1, 2)"
"	add"
"	write"
"}";

int main() {
	lexer_t l;
	Lexer_Init(&l, src);

	while (1) {
		token_t t;
		Lexer_GetNextToken(&l, &t);
		if (t.type == Eof) {
			break;
		}
		printf("type: %d, name: %s, number: %f\n", t.type, t.name, t.number);
	}
	fflush(stdout);

	return 0;
}

/*
int main() {
	ax::Lexer lexer(src);
	while (true) {
		ax::Token t = lexer.getNextToken();
		if (t.type == ax::TokenType::Eof) {
			break;
		}
		printf("type: %d, name: %s, number: %f\n", t.type, t.name.c_str(), t.number);
	}
	fflush(stdout);
	
	return 0;
}
*/
