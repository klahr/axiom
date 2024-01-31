#ifndef TOKEN_H
#define TOKEN_H

#include <string>

namespace ax {
	enum class TokenType {
		Eof,
		Keyword,
		Identifier,
		Number,
		LeftParen,
		RightParen,
		LeftBrace,
		RightBrace,
		Comma
	};

	struct Token {
		TokenType type;
		std::string name;
		double number;
	};
}

#endif

