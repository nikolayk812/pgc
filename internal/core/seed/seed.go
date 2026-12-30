// Package seed reads the built-in functions and system relations of a SQL
// dialect into the form the engine catalogs use.
//
// A dialect is a directory which an engine package embeds:
//
//	functions.jsonl  the functions it ships with
//	relations.jsonl  the system tables and views it ships with
//
// The lists are JSONL — one record per line — and either may be left out. A
// directory describing an extension holds the same files.
package seed

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/nikolayk812/pgc/internal/sql/ast"
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

// The files a dialect directory is made of.
const (
	FunctionsFile = "functions.jsonl"
	RelationsFile = "relations.jsonl"
)

// Function is a function the dialect ships with. Kind is 'f'unction,
// 'a'ggregate, 'w'indow or 'p'rocedure.
type Function struct {
	Name string `json:"name,omitempty"`
	Kind string `json:"kind,omitempty"`
	Args []Arg  `json:"args,omitempty"`
	// Returns names the result type.
	Returns  string `json:"returns"`
	Nullable bool   `json:"nullable,omitempty"`
	// NeverNull marks a result that is never NULL even when an argument
	// is, in a dialect that propagates nullability.
	NeverNull bool `json:"never_null,omitempty"`
}

// Relation is a table or view the dialect ships with, such as one of
// PostgreSQL's system catalogs. Kind is 'r' for a table or 'v' for a view, and
// defaults to a table.
type Relation struct {
	// Catalog is the database the relation belongs to, which PostgreSQL
	// reports for its own schemas and which the legacy catalog carries.
	Catalog string   `json:"catalog,omitempty"`
	Schema  string   `json:"schema"`
	Name    string   `json:"name"`
	Kind    string   `json:"kind,omitempty"`
	Columns []Column `json:"columns"`
}

// Column is one of a relation's columns.
type Column struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	NotNull bool   `json:"not_null,omitempty"`
	Array   bool   `json:"array,omitempty"`
	Length  int    `json:"length,omitempty"`
}

// Arg is one of a function's parameters. Mode is 'i'n, 'o'ut, 'b'oth, 't'able
// or 'v'ariadic, and defaults to in.
type Arg struct {
	Name       string `json:"name,omitempty"`
	Type       string `json:"type"`
	Mode       string `json:"mode,omitempty"`
	HasDefault bool   `json:"has_default,omitempty"`
}

// stream decodes name a record at a time, handing each to fn as it is read. A
// file that is not there contributes nothing, so a dialect only writes the
// files it needs. An unknown field is an error rather than something to
// ignore, so that a misspelled key is caught where it is written.
func stream[T any](fsys fs.FS, name string, fn func(T) error) error {
	f, err := fsys.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	defer f.Close()

	dec := json.NewDecoder(bufio.NewReader(f))
	dec.DisallowUnknownFields()
	for record := 1; ; record++ {
		var rec T
		if err := dec.Decode(&rec); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("seed: %s: record %d: %w", name, record, err)
		}
		if err := fn(rec); err != nil {
			return fmt.Errorf("seed: %s: record %d: %w", name, record, err)
		}
	}
}

// Functions streams a dialect's functions into the form the engine catalogs
// use. It is how an engine whose standard library lives in functions.jsonl
// hands that library to the rest of sqlc.
func Functions(fsys fs.FS, dir string) ([]*catalog.Function, error) {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("seed: %s: %w", dir, err)
	}
	var out []*catalog.Function
	err = stream(sub, FunctionsFile, func(fn Function) error {
		args := make([]*catalog.Argument, 0, len(fn.Args))
		for _, a := range fn.Args {
			args = append(args, &catalog.Argument{
				Name:       a.Name,
				Type:       &ast.TypeName{Name: a.Type},
				HasDefault: a.HasDefault,
				Mode:       argMode(a.Mode),
			})
		}
		out = append(out, &catalog.Function{
			Name:               fn.Name,
			Args:               args,
			ReturnType:         &ast.TypeName{Name: fn.Returns},
			ReturnTypeNullable: fn.Nullable,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Relations streams the relations a dialect ships with in the named schema
// into the form the engine catalogs use.
func Relations(fsys fs.FS, dir, schema string) ([]*catalog.Table, error) {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("seed: %s: %w", dir, err)
	}
	var out []*catalog.Table
	err = stream(sub, RelationsFile, func(rel Relation) error {
		if rel.Schema != schema {
			return nil
		}
		table := &catalog.Table{
			Rel:     &ast.TableName{Catalog: rel.Catalog, Schema: rel.Schema, Name: rel.Name},
			Columns: make([]*catalog.Column, 0, len(rel.Columns)),
		}
		for _, col := range rel.Columns {
			column := &catalog.Column{
				Name:      col.Name,
				Type:      ast.TypeName{Name: col.Type},
				IsNotNull: col.NotNull,
				IsArray:   col.Array,
			}
			if col.Array {
				column.ArrayDims = 1
			}
			if col.Length > 0 {
				length := col.Length
				column.Length = &length
			}
			table.Columns = append(table.Columns, column)
		}
		out = append(out, table)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// argModes maps the mode a record carries to the one the catalog uses. The
// letters are PostgreSQL's, which is where the generated function lists come
// from.
var argModes = map[string]ast.FuncParamMode{
	"i": ast.FuncParamIn,
	"o": ast.FuncParamOut,
	"b": ast.FuncParamInOut,
	"v": ast.FuncParamVariadic,
	"t": ast.FuncParamTable,
	"d": ast.FuncParamDefault,
}

func argMode(mode string) ast.FuncParamMode {
	if m, ok := argModes[mode]; ok {
		return m
	}
	return ast.FuncParamIn
}
