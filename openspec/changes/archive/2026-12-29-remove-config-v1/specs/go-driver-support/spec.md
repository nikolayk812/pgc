# Spec Delta

## MODIFIED Requirements

### Requirement: pgx/v5 is the only supported SQL package
A query set's `sql_package` (`gen.go.sql_package`) SHALL accept only `pgx/v5`. Any other value, including the removed `pgx/v4` and `database/sql`, SHALL fail code generation for that query set with the unknown-package error. sqlc SHALL exit non-zero and write nothing for that query set.

#### Scenario: pgx/v4 is rejected
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/golang_invalid_sql_package`, where `schema.sql` holds `CREATE TABLE foo (bar text);`, `query.sql` holds `-- name: SelectFoo :many` / `SELECT * FROM foo;`, and `sqlc.json` is:
  ```json
  {
      "version": "2",
      "sql": [
          {
              "schema": "schema.sql",
              "queries": "query.sql",
              "engine": "postgresql",
              "gen": {
                  "go": {
                      "out": "db",
                      "package": "db",
                      "sql_package": "pgx/v4"
                  }
              }
          }
      ]
  }
  ```
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  # package db
  error generating code: invalid options: unknown SQL package: pgx/v4
  ```

#### Scenario: database/sql is rejected
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/golang_invalid_sql_driver`, with the same `schema.sql` and `query.sql` as above and the same `sqlc.json` except `"sql_package": "database/sql"`
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  # package db
  error generating code: invalid options: unknown SQL package: database/sql
  ```

#### Scenario: pgx/v5 is accepted
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/alias/postgresql/pgx/v5`, whose `sqlc.json` sets `gen.go.sql_package` to `"pgx/v5"`
- **THEN** it succeeds and writes `go/db.go`, `go/models.go` and `go/query.sql.go` byte for byte equal to the committed goldens, where `go/db.go` imports `github.com/jackc/pgx/v5` and `github.com/jackc/pgx/v5/pgconn`

### Requirement: A deprecated option that is set prints a warning
For each query set, in config order, sqlc SHALL print to stderr `warning: package <name>: emit_prepared_queries no longer has any effect and can be removed` when `emit_prepared_queries` is `true`, then `warning: package <name>: sql_driver no longer has any effect and can be removed` when `sql_driver` is not empty, where `<name>` is the query set's Go package name. `emit_prepared_queries: false` and an empty `sql_driver` SHALL print nothing.

#### Scenario: Both options in a version 2 config warn, and false or empty values are silent
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/deprecated_go_options_v2`, where `schema.sql` holds `CREATE TABLE authors (id BIGSERIAL PRIMARY KEY, name text NOT NULL);`, `query.sql` holds `-- name: GetAuthor :one` / `SELECT id, name FROM authors WHERE id = $1;`, and `sqlc.json` is:
  ```json
  {
      "version": "2",
      "sql": [
          {
              "engine": "postgresql",
              "schema": "schema.sql",
              "queries": "query.sql",
              "gen": {
                  "go": {
                      "package": "db",
                      "out": "db",
                      "emit_methods_with_db_argument": true,
                      "emit_prepared_queries": true,
                      "sql_driver": "github.com/lib/pq"
                  }
              }
          },
          {
              "engine": "postgresql",
              "schema": "schema.sql",
              "queries": "query.sql",
              "gen": {
                  "go": {
                      "package": "quiet",
                      "out": "quiet",
                      "emit_prepared_queries": false,
                      "sql_driver": ""
                  }
              }
          }
      ]
  }
  ```
- **THEN** it exits 0 and writes `db/` and `quiet/`, each byte for byte the files its query set generates without the `emit_prepared_queries` and `sql_driver` keys (`pgx/v5` code; `db/` takes the `DBTX` as a method argument), and its stderr is exactly the two lines below, with nothing for `quiet`:
  ```
  warning: package db: emit_prepared_queries no longer has any effect and can be removed
  warning: package db: sql_driver no longer has any effect and can be removed
  ```

### Requirement: The repository carries no generator code for removed drivers
The repository SHALL hold no Go generator template, driver constant, end-to-end case or example for `database/sql`, `pgx/v4` or `github.com/go-sql-driver/mysql` code generation, apart from the cases that pin their rejection. The builds and test suites SHALL still pass once they are gone.

#### Scenario: Only the pgx templates remain
- **WHEN** `internal/codegen/golang/templates/` is listed recursively
- **THEN** it holds `template.tmpl` and `pgx/{batchCode,copyfromCopy,dbCode,interfaceCode,queryCode}.tmpl`, and nothing else

#### Scenario: No case generates with a removed driver
- **WHEN** the `sqlc.json`, `sqlc.yaml` and `sqlc.yml` files under `internal/endtoend/testdata/` and `examples/` are searched for an `sql_package` of `pgx/v4` or `database/sql`, and for the keys `sql_driver` and `emit_prepared_queries`
- **THEN** the only matches are `sql_package` in `golang_invalid_sql_package/sqlc.json` and `golang_invalid_sql_driver/sqlc.json`, and the two keys in `deprecated_go_options_v2/sqlc.json`, and no directory under `internal/endtoend/testdata/` has a path ending in `/pgx/v4` except `overrides_go_types/postgresql/pgx/v4`, which is switched to `pgx/v5` in place

#### Scenario: The removed drivers are no longer dependencies of the corpus and examples
- **WHEN** `go mod tidy` has run in `internal/endtoend/testdata/` and in `examples/`
- **THEN** `internal/endtoend/testdata/go.mod` has no `github.com/jackc/pgx/v4` requirement, direct or `// indirect`, and neither it nor `go.sum` mentions the standalone `github.com/jackc/pgtype`, `github.com/jackc/pgconn`, `github.com/jackc/pgproto3` or `github.com/jackc/chunkreader`; and `examples/go.mod` has no `github.com/lib/pq` requirement

#### Scenario: Existing builds and tests pass
- **WHEN** `go build ./...`, `go vet ./...` and `go test ./...` run at the repository root, `go build ./...` runs in `internal/endtoend/testdata/`, and `go vet --tags=examples ./...` runs in `examples/`
- **THEN** every one succeeds, with no failures beyond those in the pre-change baseline

## ADDED Requirements

### Requirement: Deprecated Go options are accepted and have no effect
A config that sets `sql_driver` or `emit_prepared_queries` on a `gen.go` block SHALL parse. The query set SHALL generate exactly the files it generates without the two keys, and `emit_methods_with_db_argument` together with `emit_prepared_queries: true` SHALL NOT be an error. The exit code SHALL stay 0 when generation succeeds.

#### Scenario: Both options change nothing in the generated code
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/deprecated_go_options_v2`, where `schema.sql` holds `CREATE TABLE authors (id BIGSERIAL PRIMARY KEY, name text NOT NULL);`, `query.sql` holds `-- name: GetAuthor :one` / `SELECT id, name FROM authors WHERE id = $1;`, and the `db` query set sets `emit_methods_with_db_argument: true`, `emit_prepared_queries: true` and `sql_driver: "github.com/lib/pq"`
- **THEN** it exits 0 and writes `db/db.go`, `db/models.go` and `db/query.sql.go`, byte for byte the files the same config generates without the `emit_prepared_queries` and `sql_driver` keys (`pgx/v5` code, with no `Prepare` function)

## REMOVED Requirements

### Requirement: The sql_driver and emit_prepared_queries options are accepted and have no effect
**Reason**: Its only scenario used a version 1 config, which pgc no longer reads. "Deprecated Go options are accepted and have no effect" states the same behaviour for `gen.go` and replaces it.
**Migration**: None. Both options are still accepted in `gen.go` and ignored with a warning.
