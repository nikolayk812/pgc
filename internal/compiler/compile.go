package compiler

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nikolayk812/pgc/internal/migrations"
	"github.com/nikolayk812/pgc/internal/multierr"
	"github.com/nikolayk812/pgc/internal/opts"
	"github.com/nikolayk812/pgc/internal/source"
	"github.com/nikolayk812/pgc/internal/sql/ast"
	"github.com/nikolayk812/pgc/internal/sql/preprocess"
	"github.com/nikolayk812/pgc/internal/sql/sqlerr"
	"github.com/nikolayk812/pgc/internal/sql/sqlpath"
)

// TODO: Rename this interface Engine
type Parser interface {
	Parse(io.Reader) ([]ast.Statement, error)
	CommentSyntax() source.CommentSyntax
	IsReservedKeyword(string) bool
}

// schemaFile is a schema file's contents, after the rewrites that are applied
// before any of it is parsed.
type schemaFile struct {
	name     string
	contents string
}

func (c *Compiler) parseCatalog(schemas []string) error {
	paths, err := sqlpath.Glob(schemas)
	if err != nil {
		return err
	}

	merr := multierr.New()
	files := make([]schemaFile, 0, len(paths))
	for _, path := range paths {
		blob, err := os.ReadFile(path)
		if err != nil {
			merr.Add(path, "", 0, err)
			continue
		}
		contents := migrations.RemoveRollbackStatements(string(blob))
		contents = migrations.RemovePsqlMetaCommands(contents)
		files = append(files, schemaFile{name: path, contents: contents})
		c.schema = append(c.schema, contents)
	}

	c.parseCatalogLegacy(files, merr)

	if len(merr.Errs()) > 0 {
		return merr
	}
	return nil
}

// parseCatalogLegacy applies the DDL in the schema files to the catalog.
func (c *Compiler) parseCatalogLegacy(files []schemaFile, merr *multierr.Error) {
	for _, file := range files {
		stmts, err := c.parser.Parse(strings.NewReader(file.contents))
		if err != nil {
			// A schema file and a query file are often the same file, so a
			// query's sqlc syntax can fail here. Look for an explanation
			// before reporting the syntax error it caused.
			if reported := addSyntaxErrors(merr, file.name, file.contents, preprocess.File(c.conf.Engine, file.contents)); !reported {
				merr.Add(file.name, file.contents, 0, err)
			}
			continue
		}

		for i := range stmts {
			if err := c.catalog.Update(stmts[i], c); err != nil {
				merr.Add(file.name, file.contents, stmts[i].Pos(), err)
				continue
			}
		}
	}
}

// statement is a parsed query awaiting analysis, with what error reporting
// needs to place it back in the file it came from.
type statement struct {
	filename string
	src      string
	pp       *preprocess.Result
	raw      *ast.RawStmt
}

func (c *Compiler) parseQueries(o opts.Parser) (*Result, error) {
	merr := multierr.New()
	files, err := sqlpath.Glob(c.conf.Queries)
	if err != nil {
		return nil, err
	}

	var stmts []statement
	for _, filename := range files {
		blob, err := os.ReadFile(filename)
		if err != nil {
			merr.Add(filename, "", 0, err)
			continue
		}
		src := string(blob)

		// sqlc syntax is not SQL. Rewrite it to native placeholders before the
		// engine parser ever sees the query, so parsers only handle SQL.
		pp := preprocess.File(c.conf.Engine, src)

		parsed, err := c.parser.Parse(strings.NewReader(pp.Text))
		if err != nil {
			if reported := addSyntaxErrors(merr, filename, src, pp); !reported {
				merr.Add(filename, src, 0, err)
			}
			continue
		}
		for _, stmt := range parsed {
			stmts = append(stmts, statement{filename: filename, src: src, pp: pp, raw: stmt.Raw})
		}
	}

	queries, errs := c.analyzeStatements(stmts, o)

	var q []*Query
	set := map[string]struct{}{}
	for i, stmt := range stmts {
		if err := errs[i]; err != nil {
			var e *sqlerr.Error
			loc := stmt.raw.Pos()
			if errors.As(err, &e) && e.Location != 0 {
				loc = e.Location
			}
			// Locations are reported against the rewritten query; map them
			// back so errors point at what the user wrote.
			loc = stmt.pp.Origin(loc)
			if e != nil && e.Location != 0 {
				e.Location = loc
			}
			merr.Add(stmt.filename, stmt.src, loc, err)
			continue
		}
		query := queries[i]
		if query == nil {
			continue
		}
		query.Metadata.Filename = filepath.Base(stmt.filename)
		queryName := query.Metadata.Name
		if queryName != "" {
			if _, exists := set[queryName]; exists {
				merr.Add(stmt.filename, stmt.src, stmt.pp.Origin(stmt.raw.Pos()), fmt.Errorf("duplicate query name: %s", queryName))
				continue
			}
			set[queryName] = struct{}{}
		}
		q = append(q, query)
	}

	if len(merr.Errs()) > 0 {
		return nil, merr
	}
	if len(q) == 0 {
		return nil, fmt.Errorf("no queries contained in paths %s", strings.Join(c.conf.Queries, ","))
	}

	return &Result{
		Catalog: c.catalog,
		Queries: q,
	}, nil
}

// analyzeStatements analyzes each statement, returning the results in the
// order the statements were given so that queries and errors come out in
// source order.
func (c *Compiler) analyzeStatements(stmts []statement, o opts.Parser) ([]*Query, []error) {
	queries := make([]*Query, len(stmts))
	errs := make([]error, len(stmts))
	for i := range stmts {
		queries[i], errs[i] = c.parseQuery(stmts[i].raw, stmts[i].pp, o)
	}
	return queries, errs
}

func addSyntaxErrors(merr *multierr.Error, filename, src string, pp *preprocess.Result) bool {
	var found bool
	for _, stmt := range pp.Statements() {
		if stmt.Err == nil {
			continue
		}
		found = true
		loc := pp.Origin(stmt.Start)
		var e *sqlerr.Error
		if errors.As(stmt.Err, &e) && e.Location != 0 {
			loc = pp.Origin(e.Location)
			e.Location = loc
		}
		merr.Add(filename, src, loc, stmt.Err)
	}
	return found
}
