package dolphin

import (
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

// defaultSchema is MySQL's standard library, read from the dialect directory's
// functions.jsonl.
func defaultSchema(name string) *catalog.Schema {
	return &catalog.Schema{Name: name, Funcs: stdlib()}
}
