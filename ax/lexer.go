package ax

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"git.sr.ht/~klahr/axiom/log"
)

type Lexer struct {
	source       string
	position     int
	readPosition int
	ch           byte
	inInlineC    bool
}

func NewLexer(source string) *Lexer {
	l := &Lexer{
		source: source,
	}
	l.source = l.preProcess(l.source)
	l.readChar()
	return l
}

func (l *Lexer) peek() byte {
	if l.readPosition >= len(l.source) {
		return 0
	}
	return l.source[l.readPosition]
}

func dirExists(path string) bool {
	if info, err := os.Stat(path); err != nil {
		return false
	} else {
		return info.IsDir()
	}
}

func (l *Lexer) preProcess(s string) string {
	regex := regexp.MustCompile(`^use (.+)$`)

	lines := strings.Split(s, "\n")

	var outputLines []string

	for _, line := range lines {
		if matches := regex.FindStringSubmatch(line); matches != nil {
			path := matches[1]

			if !dirExists(path) {
				path = filepath.Join("/usr/lib/axiom", path)
			}

			if !dirExists(path) {
				log.FatalError(fmt.Sprintf("%s is not a directory\n", path))
				continue
			}

			pattern := filepath.Join(path, "*.ax")
			files, err := filepath.Glob(pattern)
			if err != nil {
				log.Error(fmt.Sprintf("Error reading files in folder %s: %v\n", path, err))
				continue
			}

			for _, file := range files {
				content, err := os.ReadFile(file)
				if err != nil {
					fmt.Printf("Error reading file %s: %v\n", file, err)
					continue
				}
				path = path[strings.LastIndex(path, "/")+1:]
				outputLines = append(outputLines, l.namespace(path, string(content)))
			}
		} else {
			outputLines = append(outputLines, line)
		}
	}

	output := strings.Join(outputLines, "\n")
	return output
}

func (l *Lexer) namespace(n, s string) string {
	fnRegex := regexp.MustCompile(`fn (\w+)\(`)
	constRegex := regexp.MustCompile(`const (\w+)\s*=`)

	output := fnRegex.ReplaceAllStringFunc(s, func(match string) string {
		submatches := fnRegex.FindStringSubmatch(match)
		if len(submatches) > 1 {
			functionName := submatches[1]
			return fmt.Sprintf("fn %s.%s(", n, functionName)
		}
		return match
	})

	output = constRegex.ReplaceAllStringFunc(output, func(match string) string {
		submatches := constRegex.FindStringSubmatch(match)
		if len(submatches) > 1 {
			constName := submatches[1]
			return fmt.Sprintf("const %s.%s =", n, constName)
		}
		return match
	})

	return output
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.source) {
		l.ch = 0
	} else {
		l.ch = l.source[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
}

func (l *Lexer) readString() string {
	start := l.position + 1
	for {
		l.readChar()
		if l.ch == '"' {
			break
		}
		if l.ch == '\\' && l.peek() == '"' {
			l.readChar()
		}
		if l.ch == 0 {
			log.FatalError("Unterminated string literal")
		}
	}
	return l.source[start:l.position]
}

func (l *Lexer) skipComment() {
	if l.ch == '/' && l.peek() == '/' {
		l.readChar()
		l.readChar()
		for l.ch != '\n' && l.ch != 0 {
			l.readChar()
		}
	}
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' || (l.ch == '/' && l.peek() == '/') {
		if l.ch == '/' && l.peek() == '/' {
			l.skipComment()
		} else {
			l.readChar()
		}
	}
}

func (l *Lexer) readNumber() string {
	start := l.position

	if l.ch == '-' {
		l.readChar()
		if !isDigit(l.ch) && l.ch != '.' {
			l.position = start
			l.readPosition = start + 1
			l.ch = '-'
			return ""
		}
	}

	for isDigit(l.ch) {
		l.readChar()
	}
	if l.ch == '.' {
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
	}
	return l.source[start:l.position]
}

func (l *Lexer) readIdentifier() string {
	start := l.position
	if !isLetter(l.ch) {
		return ""
	}

	for isLetter(l.ch) || isDigit(l.ch) || l.ch == '.' {
		l.readChar()
	}
	return l.source[start:l.position]
}

func (l *Lexer) readLiteralBlock() string {
	start := l.position

	for {
		if l.ch == 'C' && l.peek() == '>' && l.peekAhead(2) == '>' {
			break
		}
		if l.ch == 0 {
			break
		}
		l.readChar()
	}

	return l.source[start:l.position]
}

func (l *Lexer) peekAhead(offset int) byte {
	if l.readPosition+offset-1 >= len(l.source) {
		return 0
	}
	return l.source[l.readPosition+offset-1]
}

func (l *Lexer) NextToken() Token {
	var tok Token

	l.skipWhitespace()

	if l.ch == '"' {
		literal := l.readString()
		l.readChar()
		return Token{Type: STRING, Literal: literal}
	}

	if !l.inInlineC && l.ch == '<' && l.peek() == '<' && l.peekAhead(2) == 'C' {
		l.readChar()
		l.readChar()
		l.readChar()
		l.inInlineC = true
		return Token{Type: INLINE_C_START, Literal: "<<C"}
	}

	if l.inInlineC && l.ch == 'C' && l.peek() == '>' && l.peekAhead(2) == '>' {
		l.readChar()
		l.readChar()
		l.readChar()
		l.inInlineC = false
		return Token{Type: INLINE_C_END, Literal: "C>>"}
	}

	if l.inInlineC {
		literal := l.readLiteralBlock()
		return Token{Type: INLINE_C, Literal: literal}
	}

	switch l.ch {
	case ',':
		tok = newToken(COMMA, l.ch)
	case '{':
		tok = newToken(LBRACE, l.ch)
	case '}':
		tok = newToken(RBRACE, l.ch)
	case '(':
		tok = newToken(LPAREN, l.ch)
	case ')':
		tok = newToken(RPAREN, l.ch)
	case '.':
		tok = newToken(DOT, l.ch)
	case ':':
		tok = newToken(COLON, l.ch)
	case '\n':
		tok = newToken(NEW_LINE, l.ch)
	case '=':
		tok = newToken(EQUALS, l.ch)
	case 0:
		tok.Literal = ""
		tok.Type = EOF
	default:
		if isLetter(l.ch) {
			literal := l.readIdentifier()
			tokType := lookupIdent(literal)
			return Token{Type: tokType, Literal: literal}
		} else if isDigit(l.ch) {
			literal := l.readNumber()
			return Token{Type: FLOAT, Literal: literal}
		} else {
			tok = newToken(ILLEGAL, l.ch)
		}
	}

	l.readChar()
	return tok
}

func lookupIdent(ident string) TokenType {
	keywords := map[string]TokenType{
		"use":    USE,
		"fn":     FN,
		"const":  CONST,
		"je":     JE,
		"jg":     JG,
		"jge":    JGE,
		"jgez":   JGEZ,
		"jl":     JL,
		"jle":    JLE,
		"jlez":   JLEZ,
		"jmp":    JMP,
		"jne":    JNE,
		"jnz":    JNZ,
		"jz":     JZ,
		"return": RETURN,
	}
	if tokType, ok := keywords[ident]; ok {
		return tokType
	}
	return IDENT
}

func newToken(tokenType TokenType, ch byte) Token {
	return Token{Type: tokenType, Literal: string(ch)}
}

func isLetter(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
