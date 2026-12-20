package golang

import (
	"github.com/nikolayk812/pgc/internal/codegen/golang/opts"
)

func parseDriver(sqlPackage string) opts.SQLDriver {
	switch sqlPackage {
	case opts.SQLPackagePGXV4:
		return opts.SQLDriverPGXV4
	case opts.SQLPackagePGXV5:
		return opts.SQLDriverPGXV5
	default:
		return opts.SQLDriverLibPQ
	}
}

// The engines, as the request names them.
const (
	enginePostgreSQL = "postgresql"
)

// usesPqArrays reports whether the queries pass array values through
// pq.Array. That is how lib/pq reads and writes PostgreSQL arrays, so it
// holds for PostgreSQL under database/sql; pgx scans a slice directly.
func usesPqArrays(engine string, driver opts.SQLDriver) bool {
	return !driver.IsPGX()
}
