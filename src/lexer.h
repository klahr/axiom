#ifndef LEXER_H
#define LEXER_H

#include "token.h"

namespace ax {
	class Lexer {
	public:
		Lexer(const char* source);

		Token getNextToken();
	
	private:
		Token getIdentifier();
		Token getNumber();

		const char* mSource;
		size_t mPosition;
	};
}

#endif

