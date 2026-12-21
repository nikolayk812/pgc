# Spec Delta

## MODIFIED Requirements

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
