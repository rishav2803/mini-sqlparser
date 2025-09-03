package ast

type Stmt interface {
	stmtNode()
}

type SelectStmt struct {
	TargetList  []*Target
	FromClause  []*RangeVar
	LimitClause *Const
	SortClause  []*SortBy
	WhereClause Expr
}

func (s *SelectStmt) stmtNode() {}

type DeleteStmt struct {
	RelName     string
	WhereClause Expr
}

func (d *DeleteStmt) stmtNode() {}

type InsertStmt struct {
	RelName    string
	TargetList []*Target
	Values     []Expr
}

func (i *InsertStmt) stmtNode() {}

type CreateTableStmt struct {
	RelName    string
	ColumnDefs []*ColumnDef
}

type ColumnDef struct {
	ColName string
	ColType string
	NotNull bool
}
