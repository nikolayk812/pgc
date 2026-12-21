package vetrule

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nikolayk812/pgc/internal/sql/ast"
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

// leadingColumn reports the columns a statement on one table filters by
// equality when no index on the table has any of them as its first key. It
// stays silent about every statement it does not fully understand.
func leadingColumn(q Query) []string {
	rel, where := singleTable(q.Stmt.Stmt)
	if rel == nil {
		return nil
	}
	table := lookupTable(q.Catalog, rel)
	if table == nil {
		return nil
	}
	cols, ok := equalityColumns(where)
	if !ok {
		return nil
	}
	for _, col := range cols {
		if !hasColumn(table, col) || leadsIndex(table, col) {
			return nil
		}
	}

	name := *rel.Relname
	if rel.Schemaname != nil && *rel.Schemaname != "" {
		name = *rel.Schemaname + "." + name
	}
	var msgs []string
	for _, col := range cols {
		msg := fmt.Sprintf("%s.%s is filtered by equality but no index on %s has %s as its leading key",
			name, col, name, col)
		if !slices.Contains(msgs, msg) {
			msgs = append(msgs, msg)
		}
	}
	return msgs
}

// singleTable returns the table and the WHERE of a SELECT, UPDATE or DELETE
// that has no WITH clause and names exactly one table, or nil for any other
// statement.
func singleTable(stmt ast.Node) (*ast.RangeVar, ast.Node) {
	var with *ast.WithClause
	var from []ast.Node
	var where ast.Node
	switch n := stmt.(type) {
	case *ast.SelectStmt:
		with, from, where = n.WithClause, items(n.FromClause), n.WhereClause
	case *ast.UpdateStmt:
		with, from, where = n.WithClause, slices.Concat(items(n.Relations), items(n.FromClause)), n.WhereClause
	case *ast.DeleteStmt:
		with, from, where = n.WithClause, slices.Concat(items(n.Relations), items(n.UsingClause)), n.WhereClause
	}
	if with != nil || len(from) != 1 {
		return nil, nil
	}
	rel, _ := from[0].(*ast.RangeVar)
	return rel, where
}

// lookupTable returns the catalog's table for rel, or nil when an index rule
// must not check it: a view of any kind, a system table, a table whose alias
// renames its columns, or one the catalog does not hold.
func lookupTable(c *catalog.Catalog, rel *ast.RangeVar) *catalog.Table {
	name := &ast.TableName{Name: *rel.Relname}
	if rel.Schemaname != nil {
		name.Schema = *rel.Schemaname
	}
	if strings.HasPrefix(name.Schema, "pg_") || name.Schema == "information_schema" {
		return nil
	}
	if rel.Alias != nil && len(items(rel.Alias.Colnames)) > 0 {
		return nil
	}
	table, err := c.GetTable(name)
	if err != nil || table.View {
		return nil
	}
	return &table
}

// equalityColumns returns the columns of a condition made only of column =
// value terms joined by AND. It reports false for any other condition.
func equalityColumns(n ast.Node) ([]string, bool) {
	switch n := n.(type) {
	case *ast.BoolExpr:
		if n.Boolop != ast.BoolExprTypeAnd {
			return nil, false
		}
		var cols []string
		for _, arg := range items(n.Args) {
			c, ok := equalityColumns(arg)
			if !ok {
				return nil, false
			}
			cols = append(cols, c...)
		}
		return cols, true
	case *ast.A_Expr:
		if n.Kind != ast.A_Expr_Kind_OP || len(items(n.Name)) != 1 {
			return nil, false
		}
		if op, ok := n.Name.Items[0].(*ast.String); !ok || op.Str != "=" {
			return nil, false
		}
		ref, value := n.Lexpr, n.Rexpr
		if isValue(ref) {
			ref, value = value, ref
		}
		col, ok := ref.(*ast.ColumnRef)
		if !ok || !isValue(value) {
			return nil, false
		}
		// With one table in scope, the last part always names its column.
		fields := items(col.Fields)
		name, ok := fields[len(fields)-1].(*ast.String)
		if !ok {
			return nil, false
		}
		return []string{name.Str}, true
	}
	return nil, false
}

// isValue reports whether n is a parameter or a literal, either one
// optionally cast.
func isValue(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.ParamRef, *ast.A_Const:
		return true
	case *ast.TypeCast:
		return isValue(n.Arg)
	}
	return false
}

func hasColumn(t *catalog.Table, name string) bool {
	return slices.ContainsFunc(t.Columns, func(c *catalog.Column) bool {
		return c.Name == name
	})
}

// leadsIndex reports whether an index that covers every row has col as its
// first key.
func leadsIndex(t *catalog.Table, col string) bool {
	return slices.ContainsFunc(t.Indexes, func(idx *catalog.Index) bool {
		return !idx.Partial && len(idx.Keys) > 0 && idx.Keys[0].Column == col
	})
}

func items(l *ast.List) []ast.Node {
	if l == nil {
		return nil
	}
	return l.Items
}
