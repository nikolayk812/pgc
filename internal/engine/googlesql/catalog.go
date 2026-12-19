package googlesql

import (
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

func NewCatalog() *catalog.Catalog {
	def := "main" // GoogleSQL has no implicit schema; use "main" as the default
	return &catalog.Catalog{
		DefaultSchema: def,
		Schemas: []*catalog.Schema{
			defaultSchema(def),
		},
		Extensions: map[string]struct{}{},
	}
}
