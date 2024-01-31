#include "lexer.h"
#include <cstdio>

const char* src = 
"fn main {"
"	push (1, 2)"
"	add"
"	write"
"}";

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
