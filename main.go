package main

import (
	"encoding/json"
	"fmt"

	"github.com/rishav2803/sqlparser/parser"
	"github.com/rishav2803/sqlparser/token"
)

func main() {
	input := "SELECT id,username,password, FROM users WHERE (id = 10 AND username = rishav) OR (password = thapliyal) ORDER BY id DESC LIMIT 5;"

	lex := &token.Lexer{
		Input: input,
	}
	p := parser.Parser{
		Lexer:  lex,
		CurTok: lex.NextToken(),
	}

	ast, err := p.ParseSql()
	if err != nil {
		panic(err)
	}
	b, _ := json.MarshalIndent(ast, "", "  ")
	fmt.Println(string(b))
}
