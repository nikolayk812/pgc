package ast

// DropIndexStmt is DROP INDEX [CONCURRENTLY] [IF EXISTS] name [, ...].
type DropIndexStmt struct {
	Tag NodeTag[DropIndexStmt] `json:"tag"`

	IfExists bool         `json:"if_exists"`
	Indexes  []*TableName `json:"indexes,omitempty"`
}

func (n *DropIndexStmt) Pos() int {
	return 0
}
