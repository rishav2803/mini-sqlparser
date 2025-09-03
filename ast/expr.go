package ast

type Expr interface {
	exprNode()
}

type SortDirection string

const (
	SortByAsc  SortDirection = "ASC"
	SortByDesc SortDirection = "DESC"
)

type ColumnRef struct {
	Fields []string
}

func (c *ColumnRef) exprNode() {}

type Target struct {
	Val *ColumnRef
}

type RangeVar struct {
	RelName string
}

type SortBy struct {
	Node      *ColumnRef
	Direction SortDirection
}

type Const struct {
	Val  interface{}
	Type string
}

func (c *Const) exprNode() {}

type BinaryOp struct {
	Left  Expr
	Op    string
	Right Expr
}

func (b *BinaryOp) exprNode() {}
