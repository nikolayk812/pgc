package postgresql

import (
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

func pgTemp() *catalog.Schema {
	return &catalog.Schema{Name: "pg_temp"}
}
