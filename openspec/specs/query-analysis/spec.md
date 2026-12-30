# query-analysis Specification

## Purpose

Defines which analyzer pgc uses to work out the columns and parameters of a query, so that there is one path to read, test and later replace.

## Requirements

### Requirement: Generation has one static analyzer
`sqlc generate`, `compile`, `diff` and `vet` SHALL analyze queries with the default in-memory analyzer, helped by PostgreSQL when the query set configures a `database`. No flag, config option or environment variable SHALL select another static analyzer.

#### Scenario: Existing cases generate the same code
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs, which runs sqlc on every committed schema, query file and config
- **THEN** every retained `generate`, `diff`, `vet`, `parse` and `fmt` case passes, and none of their golden files was modified

### Requirement: The coreanalyzer experiment is ignored
`SQLCEXPERIMENT=coreanalyzer` SHALL behave like any unknown experiment name: no warning, no error, and the same output as without the variable.

#### Scenario: A leftover coreanalyzer setting changes nothing
- **WHEN** `sqlc generate` runs with `SQLCEXPERIMENT=coreanalyzer` in `experiment_coreanalyzer/postgresql/stdlib/`, whose schema.sql holds `CREATE TABLE authors (id bigint PRIMARY KEY, name text NOT NULL, bio text, tags text[]);` and whose query.sql holds the queries `GetAuthor`, `ListAuthors`, `CreateAuthor` and `DeleteAuthor`
- **THEN** it exits zero, prints nothing to stderr, and writes `go/db.go`, `go/models.go` and `go/query.sql.go` exactly as committed, which is also what it writes without the variable

### Requirement: There is no analyze command
pgc SHALL have no `analyze` command. `sqlc analyze`, with or without arguments, SHALL fail like any unknown command, and `sqlc --help` SHALL NOT list it.

#### Scenario: Running analyze fails as an unknown command
- **WHEN** `sqlc analyze --dialect postgresql --schema schema.sql query.sql` runs
- **THEN** it exits with status 1, prints nothing to stdout, and its stderr is exactly the two lines `Error: unknown command "analyze" for "sqlc"` and `Run 'sqlc --help' for usage.`

### Requirement: JSON output keeps its fields
The file written by `gen.json` SHALL keep every field it had before the core analyzer was removed, including `type_expr` on columns and `name` on parameters. `type_expr` SHALL always be `null` and the parameter `name` always empty, as they already are with the default analyzer.

#### Scenario: JSON output is byte-identical
- **WHEN** `sqlc generate` runs in `codegen_json/`, a PostgreSQL config with `gen.json`
- **THEN** `gen/codegen.json` matches the committed file byte for byte, and every column in it has `"type_expr": null`

### Requirement: The repository carries no second analyzer
The repository SHALL hold no SQLite-backed catalog, no analyzer built on one, no switch that selects one, and no test context for one. The list of PostgreSQL's built-in functions and system tables SHALL stay, because the default analyzer reads it.

#### Scenario: Nothing of the core analyzer is left
- **WHEN** `go list ./internal/core/...` runs, the `go.mod` files are read, and the repository outside `openspec/` is searched for `WithCoreAnalysis` and `SQLC_TEST_CORE`
- **THEN** the only package listed is `internal/core/seed`, no module requires `github.com/ncruces/go-sqlite3`, and the search has no matches
