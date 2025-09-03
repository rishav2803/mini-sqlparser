package parser

import (
	"fmt"
	"strconv"

	"github.com/rishav2803/sqlparser/ast"
	"github.com/rishav2803/sqlparser/token"
)

type Parser struct {
	Lexer  *token.Lexer
	CurTok token.Token
}

func (p *Parser) consume() {
	p.CurTok = p.Lexer.NextToken()
}

func (p *Parser) ParseSelectColumns() []*ast.Target {
	var targetList []*ast.Target

	for {
		tok := p.CurTok
		switch tok.Type {
		case token.STAR:
			target := &ast.Target{
				Val: &ast.ColumnRef{Fields: []string{"*"}},
			}
			targetList = append(targetList, target)
			p.consume()
		case token.IDENT:
			target := &ast.Target{
				Val: &ast.ColumnRef{Fields: []string{tok.Value}},
			}
			targetList = append(targetList, target)
			p.consume()
		default:
			return targetList
		}

		if p.CurTok.Type != token.COMMA {
			break
		}
		p.consume()
	}

	return targetList
}

func (p *Parser) ParseFromClause() *ast.RangeVar {
	if p.CurTok.Type != token.FROM {
		return nil
	}
	p.consume()

	rangeVar := &ast.RangeVar{}
	if p.CurTok.Type == token.IDENT {
		rangeVar.RelName = p.CurTok.Value
		p.consume()
	}
	return rangeVar
}

func (p *Parser) ParseLimitClause() *ast.Const {
	if p.CurTok.Type != token.LIMIT {
		return nil
	}
	p.consume()

	if p.CurTok.Type != token.NUMBER {
		panic("expected value after LIMIT")
	}

	val, err := strconv.Atoi(p.CurTok.Value)
	if err != nil {
		panic("invalid number in LIMIT")
	}

	constVal := &ast.Const{Val: val, Type: "int"}
	p.consume()

	return constVal
}

func (p *Parser) ParseSortClause() *ast.SortBy {
	var sort_by *ast.SortBy = &ast.SortBy{}
	if p.CurTok.Type != token.IDENT {
		return nil
	}

	sort_by.Node = &ast.ColumnRef{Fields: []string{p.CurTok.Value}}

	p.consume()

	switch p.CurTok.Type {
	case token.SortByAsc:
		sort_by.Direction = ast.SortByAsc
		p.consume()
	case token.SortByDesc:
		sort_by.Direction = ast.SortByDesc
		p.consume()
	default:
		sort_by.Direction = ast.SortByAsc
	}
	return sort_by
}

func (p *Parser) ParseOrderClause() []*ast.SortBy {
	sortList := []*ast.SortBy{}

	if p.CurTok.Type != token.ORDER {
		return nil
	}
	p.consume()

	if p.CurTok.Type != token.BY {
		panic("expected BY after ORDER")
	}
	p.consume()

	for {
		if p.CurTok.Type != token.IDENT {
			panic("expected column name in ORDER BY")
		}

		sortBy := p.ParseSortClause()
		sortList = append(sortList, sortBy)

		if p.CurTok.Type == token.COMMA {
			p.consume()
			continue
		}

		if p.CurTok.Type == token.LIMIT || p.CurTok.Type == token.WHERE || p.CurTok.Type == token.EOF {
			break
		}

		if p.CurTok.Type != token.SEMICOLON {
			break
		}
	}

	return sortList
}

func precedenceOf(tok token.TokenType) int {
	switch tok {
	case token.OR:
		return 1
	case token.AND:
		return 2

	case token.EQ, token.NEQ, token.LT, token.GT, token.LTE, token.GTE:
		return 3

	case token.PLUS, token.MINUS:
		return 4

	default:
		return -1
	}
}

func (p *Parser) ParseWhereClauseExpression(precedence int) ast.Expr {
	var left ast.Expr

	switch p.CurTok.Type {
	case token.IDENT:
		left = &ast.ColumnRef{
			Fields: []string{p.CurTok.Value},
		}
		p.consume()

	case token.LPAREN:
		p.consume()
		left = p.ParseWhereClauseExpression(0)
		if p.CurTok.Type != token.RPAREN {
			panic("expected closing parenthesis")
		}
		p.consume()

	case token.NUMBER, token.STRING:
		left = &ast.Const{
			Val: p.CurTok.Value,
		}
		p.consume()

	default:
		panic(fmt.Sprintf("unexpected token in expression: %v", p.CurTok))
	}

	for {
		opPrec := precedenceOf(p.CurTok.Type)
		if opPrec < precedence {
			break
		}

		op := p.CurTok.Value
		p.consume()

		right := p.ParseWhereClauseExpression(opPrec + 1)

		left = &ast.BinaryOp{
			Left:  left,
			Op:    op,
			Right: right,
		}
	}

	return left
}

func (p *Parser) ParseWhereClause() ast.Expr {
	if p.CurTok.Type != token.WHERE {
		return nil
	}

	p.consume()

	where_clause := p.ParseWhereClauseExpression(0)

	return where_clause
}

func (p *Parser) ParseSelectStmt() *ast.SelectStmt {
	if p.CurTok.Type != token.SELECT {
		return nil
	}
	p.consume()

	stmt := &ast.SelectStmt{}
	stmt.TargetList = p.ParseSelectColumns()
	stmt.FromClause = []*ast.RangeVar{p.ParseFromClause()}

	for {
		switch p.CurTok.Type {
		case token.WHERE:
			stmt.WhereClause = p.ParseWhereClause()
		case token.ORDER:
			stmt.SortClause = p.ParseOrderClause()
		case token.LIMIT:
			stmt.LimitClause = p.ParseLimitClause()
		default:
			return stmt
		}
	}
}

func (p *Parser) ParseSql() (*ast.SelectStmt, error) {
	switch p.CurTok.Type {
	case token.SELECT:
		return p.ParseSelectStmt(), nil
	default:
		return nil, fmt.Errorf("unexpected token %s, expected SQL statement", p.CurTok.Type)
	}
}
