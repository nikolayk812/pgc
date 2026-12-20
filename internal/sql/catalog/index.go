package catalog

import (
	"strings"

	"github.com/nikolayk812/pgc/internal/sql/ast"
)

// Index is an index on a table: one CREATE INDEX made, or one a PRIMARY KEY
// or UNIQUE constraint implies. The Table that holds it is its table.
type Index struct {
	Name    string     // the written name, the constraint's name, or a chosen one
	Keys    []IndexKey // key parts in order; Keys[0] is the leading key
	Unique  bool       // also true for a primary key
	Primary bool       // the table's primary key
	Method  string     // access method, lower case: "btree", "hash", "gin", ...
	Partial bool       // the index has a WHERE predicate and covers only some rows
}

// IndexKey is one key part of an index.
type IndexKey struct {
	Column string // the key's column; "" when the key is an expression
}

// newIndexKey turns one IndexElem into a key part. An expression that is
// only a column, as in ((email)), counts as that column.
func newIndexKey(elem *ast.IndexElem) IndexKey {
	if elem.Name != nil && *elem.Name != "" {
		return IndexKey{Column: *elem.Name}
	}
	if ref, ok := elem.Expr.(*ast.ColumnRef); ok && ref.Fields != nil && len(ref.Fields.Items) == 1 {
		if s, ok := ref.Fields.Items[0].(*ast.String); ok {
			return IndexKey{Column: s.Str}
		}
	}
	return IndexKey{}
}

// indexMethod is the access method in lower case, or btree when none is
// written.
func indexMethod(am *string) string {
	if am == nil || *am == "" {
		return "btree"
	}
	return strings.ToLower(*am)
}

// indexName is the name PostgreSQL gives an unnamed index in the simple
// case: <table>_<columns>_<label>, with "expr" for an expression key. It is
// not truncated to 63 bytes and gets no number when the name is taken.
func indexName(table string, keys []IndexKey, label string) string {
	parts := []string{table}
	for _, key := range keys {
		if key.Column == "" {
			parts = append(parts, "expr")
		} else {
			parts = append(parts, key.Column)
		}
	}
	parts = append(parts, label)
	return strings.Join(parts, "_")
}

// hasIndex reports whether a table of the schema holds an index called name.
func (s *Schema) hasIndex(name string) bool {
	for _, t := range s.Tables {
		for _, idx := range t.Indexes {
			if idx.Name == name {
				return true
			}
		}
	}
	return false
}

func (c *Catalog) createIndex(stmt *ast.IndexStmt) error {
	if stmt.Relation == nil || stmt.Relation.Relname == nil {
		return nil
	}
	rel := &ast.TableName{Name: *stmt.Relation.Relname}
	if stmt.Relation.Schemaname != nil {
		rel.Schema = *stmt.Relation.Schemaname
	}
	schema, table, err := c.getTable(rel)
	if err != nil {
		// An index on a table the catalog does not hold is ignored.
		return nil
	}
	idx := &Index{
		Unique: stmt.Unique,
		Method: indexMethod(stmt.AccessMethod),
	}
	if stmt.IndexParams != nil {
		for _, item := range stmt.IndexParams.Items {
			if elem, ok := item.(*ast.IndexElem); ok {
				idx.Keys = append(idx.Keys, newIndexKey(elem))
			}
		}
	}
	// The converter turns an absent WHERE clause into an *ast.TODO.
	if _, todo := stmt.WhereClause.(*ast.TODO); stmt.WhereClause != nil && !todo {
		idx.Partial = true
	}
	if stmt.Idxname != nil && *stmt.Idxname != "" {
		if schema.hasIndex(*stmt.Idxname) {
			// A name already recorded is not recorded again.
			return nil
		}
		idx.Name = *stmt.Idxname
	} else {
		// A chosen name gets no number when taken (deferred), so two
		// unnamed indexes on the same keys share a name.
		idx.Name = indexName(table.Rel.Name, idx.Keys, "idx")
	}
	table.Indexes = append(table.Indexes, idx)
	return nil
}

// addConstraintIndexes appends the index each PRIMARY KEY or UNIQUE
// constraint implies. A constraint that adopts an existing index (USING
// INDEX) adds nothing.
func (table *Table) addConstraintIndexes(cons []*ast.Constraint) {
	for _, con := range cons {
		if con == nil || (con.Indexname != nil && *con.Indexname != "") {
			continue
		}
		primary := con.Contype == ast.ConstrTypePrimary
		if !primary && con.Contype != ast.ConstrTypeUnique {
			continue
		}
		idx := &Index{
			Unique:  true,
			Primary: primary,
			Method:  indexMethod(con.AccessMethod),
		}
		if con.Keys != nil {
			for _, item := range con.Keys.Items {
				if s, ok := item.(*ast.String); ok {
					idx.Keys = append(idx.Keys, IndexKey{Column: s.Str})
				}
			}
		}
		switch {
		case con.Conname != nil && *con.Conname != "":
			idx.Name = *con.Conname
		case primary:
			idx.Name = table.Rel.Name + "_pkey"
		default:
			idx.Name = indexName(table.Rel.Name, idx.Keys, "key")
		}
		table.Indexes = append(table.Indexes, idx)
	}
}

func (c *Catalog) dropIndex(stmt *ast.DropIndexStmt) error {
	for _, name := range stmt.Indexes {
		ns := name.Schema
		if ns == "" {
			ns = c.DefaultSchema
		}
		schema, err := c.getSchema(ns)
		if err != nil {
			continue
		}
	tables:
		for _, t := range schema.Tables {
			for i, idx := range t.Indexes {
				if idx.Name == name.Name {
					t.Indexes = append(t.Indexes[:i], t.Indexes[i+1:]...)
					break tables
				}
			}
		}
	}
	return nil
}

// renameIndexColumn renames column old to new in every key of the table's
// indexes. Expression keys are not rewritten.
func (table *Table) renameIndexColumn(old, new string) {
	for _, idx := range table.Indexes {
		for i := range idx.Keys {
			if idx.Keys[i].Column == old {
				idx.Keys[i].Column = new
			}
		}
	}
}

// dropIndexesReferencing removes every index of the table with col among
// its key columns.
func (table *Table) dropIndexesReferencing(col string) {
	var kept []*Index
	for _, idx := range table.Indexes {
		keyed := false
		for _, key := range idx.Keys {
			if key.Column == col {
				keyed = true
				break
			}
		}
		if !keyed {
			kept = append(kept, idx)
		}
	}
	table.Indexes = kept
}
