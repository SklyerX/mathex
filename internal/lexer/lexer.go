package lexer

type Lexer struct {
	input string
	pos   int // current char
	line  int // for error reporting
}

type TokenType string

const (
	TOKEN_IDENT    TokenType = "IDENT"
	TOKEN_NUMBER   TokenType = "NUMBER"
	TOKEN_STRING   TokenType = "STRING"
	TOKEN_LPAREN   TokenType = "("
	TOKEN_RPAREN   TokenType = ")"
	TOKEN_LBRACKET TokenType = "["
	TOKEN_RBRACKET TokenType = "]"
	TOKEN_COMMA    TokenType = ","
	TOKEN_COLON    TokenType = ":"
	TOKEN_DOT      TokenType = "."
	TOKEN_CARET    TokenType = "^"
	TOKEN_PLUS     TokenType = "+"
	TOKEN_MINUS    TokenType = "-"
	TOKEN_STAR     TokenType = "*"
	TOKEN_SLASH    TokenType = "/"
	TOKEN_EQ       TokenType = "="
	TOKEN_LT       TokenType = "<"
	TOKEN_GT       TokenType = ">"
	TOKEN_PIPE     TokenType = "|"
	TOKEN_NEWLINE  TokenType = "NEWLINE"
	TOKEN_EOF      TokenType = "EOF"
	TOKEN_ILLEGAL  TokenType = "ILLEGAL"
)

type Token struct {
	Type    TokenType
	Literal string
	Line    int
}

func newToken(t TokenType, literal string, line int) Token {
	return Token{Type: t, Literal: literal, Line: line}
}

func New(input string) *Lexer {
	return &Lexer{input: input, pos: 0, line: 1}
}

func (l *Lexer) ch() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) peek() byte {
	if l.pos+1 >= len(l.input) {
		return 0
	}

	return l.input[l.pos+1]
}

func (l *Lexer) advance() {
	if l.pos >= len(l.input) {
		return
	}

	if l.input[l.pos] == '\n' {
		l.line++
	}

	l.pos++
}

func (l *Lexer) skipWhitespace() {
	for l.ch() == ' ' || l.ch() == '\t' {
		l.advance()
	}
}

func (l *Lexer) readIdent() string {
	start := l.pos
	for isLetter(l.ch()) {
		l.advance()
	}
	return l.input[start:l.pos]
}

func (l *Lexer) readNumber() string {
	start := l.pos
	for isNumber(l.ch()) {
		l.advance()
	}
	return l.input[start:l.pos]
}

func (l *Lexer) readString() string {
	l.advance()
	start := l.pos
	for l.ch() != '"' {
		l.advance()
	}
	result := l.input[start:l.pos]
	l.advance()
	return result
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.ch() == 0 {
		return newToken(TOKEN_EOF, "", l.line)
	}

	if isLetter(l.ch()) {
		lit := l.readIdent()
		return newToken(TOKEN_IDENT, lit, l.line)
	}

	if isNumber(l.ch()) {
		lit := l.readNumber()
		return newToken(TOKEN_NUMBER, lit, l.line)
	}

	if l.ch() == '"' {
		lit := l.readString()
		return newToken(TOKEN_STRING, lit, l.line)
	}

	if l.ch() == '\n' {
		l.advance()
		return newToken(TOKEN_NEWLINE, "\n", l.line)
	}

	switch l.ch() {
	case '(':
		l.advance()
		return newToken(TOKEN_LPAREN, "(", l.line)
	case ')':
		l.advance()
		return newToken(TOKEN_RPAREN, ")", l.line)
	case '[':
		l.advance()
		return newToken(TOKEN_LBRACKET, "[", l.line)
	case ']':
		l.advance()
		return newToken(TOKEN_RBRACKET, "]", l.line)
	case ',':
		l.advance()
		return newToken(TOKEN_COMMA, ",", l.line)
	case '.':
		l.advance()
		return newToken(TOKEN_DOT, ".", l.line)
	case '^':
		l.advance()
		return newToken(TOKEN_CARET, "^", l.line)
	case '+':
		l.advance()
		return newToken(TOKEN_PLUS, "+", l.line)
	case '-':
		l.advance()
		return newToken(TOKEN_MINUS, "-", l.line)
	case '*':
		l.advance()
		return newToken(TOKEN_STAR, "*", l.line)
	case '/':
		l.advance()
		return newToken(TOKEN_SLASH, "/", l.line)
	case '=':
		l.advance()
		return newToken(TOKEN_EQ, "=", l.line)
	case '<':
		l.advance()
		return newToken(TOKEN_LT, "<", l.line)
	case '>':
		l.advance()
		return newToken(TOKEN_GT, ">", l.line)
	case '|':
		l.advance()
		return newToken(TOKEN_PIPE, "|", l.line)
	default:
		return newToken(TOKEN_ILLEGAL, "", l.line)
	}
}

func isNumber(c byte) bool {
	return (c >= '0' && c <= '9') || c == '.'
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}
