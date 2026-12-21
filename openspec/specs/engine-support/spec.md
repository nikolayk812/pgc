# engine-support Specification

## Purpose

Defines which database engines pgc accepts: PostgreSQL only. Removing the engines upstream sqlc also supports must leave PostgreSQL output exactly as it was.

## Requirements

### Requirement: PostgreSQL is the only supported engine
pgc SHALL accept `postgresql` as the only value of a query set's `engine`. A query set naming any other engine, including the removed `mysql`, `sqlite`, `duckdb`, `clickhouse`, `mssql` and `googlesql`, SHALL fail with the existing unknown-engine error and generate nothing.

#### Scenario: Removed engine is rejected
- **WHEN** `sqlc generate` runs on a `version: "2"` config with one query set `engine: "mysql"`, `schema: query.sql`, `queries: query.sql` and `gen.go.out: db`, where `query.sql` holds `-- name: Test :exec` / `SELECT 1;`
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly `error creating compiler: unknown engine: mysql`

### Requirement: PostgreSQL output is unchanged
Removing the other engines SHALL NOT change anything sqlc produces for a PostgreSQL configuration: generated code, `vet`, `parse`, `analyze` and `fmt` output, and error messages.

#### Scenario: Existing PostgreSQL cases pass unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs
- **THEN** every retained case passes against its committed golden output. Removing the engines modified none of them. The goldens of cases that generate with the default `sql_package` were regenerated once, as `pgx/v5` output, by the change that made `pgx/v5` the only driver (spec go-driver-support)

### Requirement: The repository carries no code for removed engines
The repository SHALL hold no parser, converter, dialect seed, goldeneye generator, test helper, example, end-to-end case or Go codegen type mapper for a removed engine. The existing builds and test suites SHALL still pass once they are gone.

#### Scenario: Only the PostgreSQL engine directory remains
- **WHEN** `internal/engine/` is listed
- **THEN** it holds `postgresql` and nothing else

#### Scenario: Only the PostgreSQL type mapper remains
- **WHEN** `internal/codegen/golang/` is listed
- **THEN** its only `*_type.go` files are `go_type.go` (the shared dispatcher) and `postgresql_type.go`, and it has no `mysql_type.go`, `sqlite_type.go`, `clickhouse_type.go`, `duckdb_type.go`, `googlesql_type.go`, `mssql_type.go` or `type_expr.go`

#### Scenario: Existing builds and tests pass
- **WHEN** `go build ./...`, `go vet ./...` and `go test ./...` run at the repository root, and `go build ./...` runs in `examples/`, `internal/goldeneye/` and `internal/endtoend/testdata/`
- **THEN** every one succeeds, with no failures beyond those in the pre-change baseline
