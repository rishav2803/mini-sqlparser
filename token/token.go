package token

import (
	"strings"
	"unicode"
)

type TokenType string

// Keywords
const (
	SELECT     TokenType = "select"
	INSERT     TokenType = "insert"
	UPDATE     TokenType = "update"
	DELETE     TokenType = "delete"
	FROM       TokenType = "from"
	INTO       TokenType = "into"
	WHERE      TokenType = "where"
	VALUES     TokenType = "values"
	SET        TokenType = "set"
	AS         TokenType = "as"
	AND        TokenType = "and"
	OR         TokenType = "or"
	ORDER      TokenType = "order"
	BY         TokenType = "by"
	LIMIT      TokenType = "limit"
	NOT        TokenType = "not"
	STAR       TokenType = "*"
	SortByAsc  TokenType = "asc"
	SortByDesc TokenType = "desc"
)

const IDENT TokenType = "IDENT"

const (
	NUMBER TokenType = "NUMBER"
	STRING TokenType = "STRING"
	BOOL   TokenType = "BOOL"
	FLOAT  TokenType = "FLOAT"
	NULL   TokenType = "NULL"
)

const (
	PLUS  TokenType = "+"
	MINUS TokenType = "-"
	DIV   TokenType = "/"
	EQ    TokenType = "="
	NEQ   TokenType = "!="
	LT    TokenType = "<"
	GT    TokenType = ">"
	LTE   TokenType = "<="
	GTE   TokenType = ">="
)

const (
	COMMA     TokenType = ","
	SEMICOLON TokenType = ";"
	LPAREN    TokenType = "("
	RPAREN    TokenType = ")"
	DOT       TokenType = "."
	EOF       TokenType = "EOF"
)

type Token struct {
	Type  TokenType
	Value string
}

type Lexer struct {
	Input string
	Pos   int
}

var keywords = map[string]TokenType{
	"select": SELECT,
	"insert": INSERT,
	"update": UPDATE,
	"delete": DELETE,
	"from":   FROM,
	"into":   INTO,
	"where":  WHERE,
	"values": VALUES,
	"set":    SET,
	"as":     AS,
	"and":    AND,
	"or":     OR,
	"order":  ORDER,
	"by":     BY,
	"limit":  LIMIT,
	"not":    NOT,
	"desc":   SortByDesc,
	"asc":    SortByAsc,
	"*":      STAR,
}

func lookupIdent(ident string) TokenType {
	if tok, ok := keywords[strings.ToLower(ident)]; ok {
		return tok
	}
	return IDENT
}

func (l *Lexer) skipWhitespace() {
	for l.Pos < len(l.Input) && unicode.IsSpace(rune(l.Input[l.Pos])) {
		l.Pos++
	}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.Pos >= len(l.Input) {
		return Token{Type: EOF, Value: ""}
	}

	ch := rune(l.Input[l.Pos])

	if ch == '\'' || ch == '"' {
		quoteType := ch
		l.Pos++

		start := l.Pos

		for l.Pos < len(l.Input) && rune(l.Input[l.Pos]) != quoteType {
			l.Pos++
		}

		if l.Pos >= len(l.Input) {
			panic("unterminated string literal")
		}

		literal := l.Input[start:l.Pos]

		return Token{
			Type:  STRING,
			Value: literal,
		}
	}

	if unicode.IsDigit(ch) {
		start := l.Pos
		for l.Pos < len(l.Input) && unicode.IsDigit(rune(l.Input[l.Pos])) {
			l.Pos++
		}
		lit := l.Input[start:l.Pos]
		return Token{Type: NUMBER, Value: lit}
	}

	if unicode.IsLetter(ch) {
		start := l.Pos
		for l.Pos < len(l.Input) && (unicode.IsLetter(rune(l.Input[l.Pos])) || unicode.IsDigit(rune(l.Input[l.Pos]))) {
			l.Pos++
		}
		lit := l.Input[start:l.Pos]
		// print("lit is", lit)
		return Token{Type: lookupIdent(lit), Value: lit}
	}

	switch ch {
	case '+':
		l.Pos++
		return Token{Type: PLUS, Value: "+"}
	case '-':
		l.Pos++
		return Token{Type: MINUS, Value: "-"}
	case '*':
		l.Pos++
		return Token{Type: lookupIdent("*"), Value: "*"}
	case '/':
		l.Pos++
		return Token{Type: DIV, Value: "/"}
	case ',':
		l.Pos++
		return Token{Type: COMMA, Value: ","}
	case ';':
		l.Pos++
		return Token{Type: SEMICOLON, Value: ";"}
	case '(':
		l.Pos++
		return Token{Type: LPAREN, Value: "("}
	case ')':
		l.Pos++
		return Token{Type: RPAREN, Value: ")"}
	case '=':
		l.Pos++
		return Token{Type: EQ, Value: "="}
	case '<':
		l.Pos++
		if l.Pos < len(l.Input) && l.Input[l.Pos] == '=' {
			l.Pos++
			return Token{Type: LTE, Value: "<="}
		}
		return Token{Type: LT, Value: "<"}
	case '>':
		l.Pos++
		if l.Pos < len(l.Input) && l.Input[l.Pos] == '=' {
			l.Pos++
			return Token{Type: GTE, Value: ">="}
		}
		return Token{Type: GT, Value: ">"}
	case '!':
		if l.Pos+1 < len(l.Input) && l.Input[l.Pos+1] == '=' {
			l.Pos += 2
			return Token{Type: NEQ, Value: "!="}
		}
	}
	l.Pos++
	return Token{Type: IDENT, Value: string(ch)}
}
