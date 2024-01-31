#include "lexer.h"
#include <cstring>
#include <ctype.h>

namespace ax {
	Lexer::Lexer(const char* source)
		: mSource(source)
		, mPosition(0)
	{}

	Token Lexer::getNextToken() {
		const size_t length = strlen(mSource);	

		while (mPosition < length && isspace(mSource[mPosition])) {
			++mPosition;
		}
		
		if (mPosition >= length) {
			return Token {
				TokenType::Eof,
				"",
				0
			};
		}

		char c = mSource[mPosition];
		if (isalpha(c)) {
			return getIdentifier();
		} else if (isdigit(c)) {
			return getNumber();
		} else {
			++mPosition;
			switch (c) {
				case '{':
					return Token {
						TokenType::LeftBrace, "{", 0
					};
				case '}':
					return Token {
						TokenType::RightBrace, "}", 0
					};
				case '(':
					return Token {
						TokenType::LeftParen, "(", 0
					};
				case ')':
					return Token {
						TokenType::RightParen, ")", 0
					};
				case ',':
					return Token {
						TokenType::Comma, ",", 0
					};
				default:
					break;
			}
		}
		return Token {
			TokenType::Eof,
			"",
			0
		};
	}

	Token Lexer::getIdentifier() {
		const size_t length = strlen(mSource);	
		char identifier[128] = { 0 };
		
		while (mPosition < length && (isalnum(mSource[mPosition]) || mSource[mPosition] == '_')) {
			identifier[strlen(identifier)] = mSource[mPosition];
			mPosition++;
		}

		if (strcmp(identifier, "fn") == 0) {
			return Token {
				TokenType::Keyword,
				identifier,
				0
			};
		} else if (strcmp(identifier, "push") == 0) {
			return Token {
				TokenType::Keyword,
				identifier,
				0
			};
		} else {
			return Token {
				TokenType::Identifier,
				identifier,
				0
			};
		}
	}

	Token Lexer::getNumber() {
		const size_t length = strlen(mSource);	
		char number[128] = { 0 };
		
		while (mPosition < length && isdigit(mSource[mPosition])) {
			number[strlen(number)] = mSource[mPosition];
			mPosition++;
		}

		return Token {
			TokenType::Number,
			number,
			atof(number)
		};
	}
}

