package compiler

import (
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

type Result struct {
	Catalog *catalog.Catalog
	Queries []*Query
}
