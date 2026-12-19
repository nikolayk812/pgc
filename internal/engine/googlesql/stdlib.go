package googlesql

import (
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

func defaultSchema(name string) *catalog.Schema {
	return &catalog.Schema{Name: name}
}
