package postgresql

import (
	"embed"
	"sync"

	"github.com/nikolayk812/pgc/internal/core/seed"
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

// The dialect directory holds what sqlc knows PostgreSQL by, all generated from
// a live PostgreSQL 16 server by goldeneye (internal/goldeneye), which also
// checks the files against one. functions.jsonl is pg_catalog's functions, and
// relations.jsonl the tables and views of pg_catalog and information_schema.
// Each contrib extension sqlc knows is a directory under extensions/ holding
// the functions CREATE EXTENSION adds.
//
//go:embed dialect
var dialectFS embed.FS

// pgCatalogFuncs is pg_catalog's functions in the form the catalog uses. The
// list runs to thousands of entries and never changes within a run, so it is
// read once.
var pgCatalogFuncs = sync.OnceValue(func() []*catalog.Function {
	funcs, err := seed.Functions(dialectFS, "dialect")
	if err != nil {
		// The list is embedded in the binary: a failure here means sqlc was
		// built from a broken tree, which no caller can do anything about.
		panic(err)
	}
	return funcs
})
