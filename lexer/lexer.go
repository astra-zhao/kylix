package lexer

import (
	"kylix/token"
	"strings"
	"unicode"
)

type Lexer struct {
	input        string
	position     int  // current position in input (points to current char)
	readPosition int  // current reading position in input (after current char)
	ch           byte // current char under examination
	line         int
	column       int
}

func New(input string) *Lexer {
	l := &Lexer{input: input, line: 1, column: 0}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
	l.column++
	if l.ch == '\n' {
		l.line++
		l.column = 0
	}
}

func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	for {
		l.skipWhitespace()
		start := l.position
		if bad := l.skipComments(); bad != nil {
			return *bad
		}
		if start == l.position {
			break
		}
	}

	tok.Line = l.line
	tok.Column = l.column

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			l.readChar()
			tok = l.newToken(token.EQ, "==")
		} else if l.peekChar() == '>' {
			l.readChar()
			tok = l.newToken(token.FAT_ARROW, "=>")
		} else {
			tok = l.newToken(token.ASSIGN, string(l.ch))
		}
	case '+':
		tok = l.newToken(token.PLUS, string(l.ch))
	case '-':
		if l.peekChar() == '>' {
			l.readChar()
			tok = l.newToken(token.ARROW, "->")
		} else {
			tok = l.newToken(token.MINUS, string(l.ch))
		}
	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			tok = l.newToken(token.NOT_EQ, "!=")
		} else {
			tok = l.newToken(token.BANG, string(l.ch))
		}
	case '*':
		tok = l.newToken(token.ASTERISK, string(l.ch))
	case '/':
		tok = l.newToken(token.SLASH, string(l.ch))
	case '<':
		if l.peekChar() == '=' {
			l.readChar()
			tok = l.newToken(token.LT_EQ, "<=")
		} else if l.peekChar() == '>' {
			l.readChar()
			tok = l.newToken(token.NOT_EQ, "<>")
		} else {
			tok = l.newToken(token.LT, string(l.ch))
		}
	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok = l.newToken(token.GT_EQ, ">=")
		} else {
			tok = l.newToken(token.GT, string(l.ch))
		}
	case ':':
		if l.peekChar() == '=' {
			l.readChar()
			tok = l.newToken(token.ASSIGN_OP, ":=")
		} else {
			tok = l.newToken(token.COLON, string(l.ch))
		}
	case ';':
		tok = l.newToken(token.SEMICOLON, string(l.ch))
	case ',':
		tok = l.newToken(token.COMMA, string(l.ch))
	case '.':
		if l.peekChar() == '.' {
			l.readChar()
			tok = l.newToken(token.DOTDOT, "..")
		} else {
			tok = l.newToken(token.DOT, string(l.ch))
		}
	case '(':
		tok = l.newToken(token.LPAREN, string(l.ch))
	case ')':
		tok = l.newToken(token.RPAREN, string(l.ch))
	case '{':
		tok = l.newToken(token.LBRACE, string(l.ch))
	case '}':
		tok = l.newToken(token.RBRACE, string(l.ch))
	case '[':
		tok = l.newToken(token.LBRACKET, string(l.ch))
	case ']':
		tok = l.newToken(token.RBRACKET, string(l.ch))
	case '\'', '"':
		return l.readQuoted(tok, false)
	case '$':
		if l.peekChar() == '"' {
			l.readChar()
			return l.readQuoted(tok, true)
		}
		tok = l.newToken(token.ILLEGAL, string(l.ch))
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if isLetter(l.ch) {
			tok.Line = l.line
			tok.Column = l.column
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(strings.ToLower(tok.Literal))
			return tok
		} else if isDigit(l.ch) {
			tok.Line = l.line
			tok.Column = l.column
			return l.readNumber()
		} else {
			tok = l.newToken(token.ILLEGAL, string(l.ch))
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) newToken(tokenType token.TokenType, literal string) token.Token {
	return token.Token{Type: tokenType, Literal: literal, Line: l.line, Column: l.column}
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) skipComments() *token.Token {
	// Handle // line comments
	if l.ch == '/' && l.peekChar() == '/' {
		for l.ch != '\n' && l.ch != 0 {
			l.readChar()
		}
	}
	// Handle (* block comments *)
	if l.ch == '(' && l.peekChar() == '*' {
		line, column := l.line, l.column
		l.readChar()
		l.readChar()
		for !(l.ch == '*' && l.peekChar() == ')') && l.ch != 0 {
			l.readChar()
		}
		if l.ch == 0 {
			return &token.Token{Type: token.ILLEGAL, Literal: "unterminated block comment", Line: line, Column: column}
		}
		l.readChar()
		l.readChar()
	}
	return nil
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) readNumber() token.Token {
	position := l.position
	line := l.line
	column := l.column
	tokType := token.TokenType(token.INT)

	for isDigit(l.ch) {
		l.readChar()
	}

	if l.ch == '.' && isDigit(l.peekChar()) {
		tokType = token.FLOAT
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
	}

	return token.Token{Type: tokType, Literal: l.input[position:l.position], Line: line, Column: column}
}

func (l *Lexer) readQuoted(tok token.Token, interpolated bool) token.Token {
	quote := l.ch
	l.readChar()
	start, depth := l.position, 0
	for l.ch != 0 {
		if l.ch == quote && depth == 0 {
			tok.Literal = l.input[start:l.position]
			tok.Type = token.STRING
			if interpolated || (quote == '\'' && strings.Contains(tok.Literal, "${")) {
				tok.Type = token.STRING_INTERPOLATION
			}
			l.readChar()
			return tok
		}
		if interpolated {
			if l.ch == '{' {
				depth++
			} else if l.ch == '}' && depth > 0 {
				depth--
			}
		}
		l.readChar()
	}
	tok.Type = token.ILLEGAL
	tok.Literal = "unterminated string"
	if interpolated {
		tok.Literal = "unterminated interpolated string"
	}
	return tok
}

func isLetter(ch byte) bool {
	return unicode.IsLetter(rune(ch)) || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
