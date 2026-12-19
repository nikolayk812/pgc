package googlesql

import (
	"embed"

	"github.com/nikolayk812/pgc/internal/core"
	"github.com/nikolayk812/pgc/internal/core/seed"
)

//go:embed dialect
var dialectFS embed.FS

// Dialect returns the catalog option that seeds GoogleSQL's type system.
func Dialect() core.Option {
	return seed.Dialect(dialectFS, "dialect")
}
