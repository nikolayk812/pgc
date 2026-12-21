// Package vetrule holds the vet rules that are built in to the binary and
// written in Go. They read what the compiler produced for a query, its
// catalog and its parsed statement, which a CEL rule cannot see.
package vetrule

import (
	"github.com/nikolayk812/pgc/internal/sql/ast"
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

// Query is what a rule is given to check.
type Query struct {
	Catalog *catalog.Catalog
	Stmt    *ast.RawStmt
}

// Rule is one built-in vet rule.
type Rule struct {
	Name string
	// Check returns one message per finding, in output order, without the
	// file, query or rule prefix.
	Check func(Query) []string
}

// All returns every built-in rule.
func All() []Rule {
	return []Rule{
		{Name: "pgc/index/leading-column", Check: leadingColumn},
	}
}
