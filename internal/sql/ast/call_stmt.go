package ast

import "github.com/nikolayk812/pgc/internal/sql/format"

type CallStmt struct {
	Tag NodeTag[CallStmt] `json:"tag"`

	FuncCall *FuncCall `json:"func_call,omitempty"`
}

func (n *CallStmt) Pos() int {
	if n.FuncCall == nil {
		return 0
	}
	return n.FuncCall.Pos()
}

func (n *CallStmt) Format(buf *TrackedBuffer, d format.Dialect) {
	buf.WriteString("CALL ")
	buf.astFormat(n.FuncCall, d)
}
