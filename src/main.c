#include "lexer.h"
#include "file.h"
#include <stdio.h>

const char* src = 
"fn main {"
"	push (1, 2);"
"	add;"
"	write;"
"}";

int main(int argc, char** argv) {
	file_t f;

	File_Open(&f, argv[1]);

	printf("'%s'", f.buffer);

	lexer_t l;
	Lexer_Init(&l, f.buffer);

	while (1) {
		token_t t;
		Lexer_GetNextToken(&l, &t);
		if (t.type == Eof) {
			break;
		}
		printf("type: %d, name: %s number: %f\n", t.type, t.name, t.number);
	}
	fflush(stdout);

	File_Close(&f);

	return 0;
}
