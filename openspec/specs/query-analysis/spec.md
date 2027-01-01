# query-analysis Specification

## Purpose

Defines which analyzer pgc uses to work out the columns and parameters of a query, so that there is one path to read, test and later replace.

## Requirements

### Requirement: PostgreSQL analyzes every query
`sqlc generate`, `compile`, `diff` and `vet` SHALL first send every query, with sqlc syntax replaced by plain SQL, to the PostgreSQL database of its query set through the extended query protocol. A query PostgreSQL rejects SHALL fail with PostgreSQL's message, at the error's position if PostgreSQL gives one, and SHALL NOT be analyzed further. For a query with `*` or `sqlc.embed`, the expanded SQL that ends up in the generated code SHALL be checked by PostgreSQL as well.

#### Scenario: A query PostgreSQL rejects fails
- **WHEN** `sqlc generate` runs in `invalid_insert_unknown_column/postgresql/pgx/`, whose config sets `database.managed: true` and whose query inserts into `missing_column`, which `authors` does not have
- **THEN** it exits non-zero, and stderr is exactly the committed `stderr.txt`, which holds PostgreSQL's message `column "missing_column" of relation "authors" does not exist`

#### Scenario: An error in a query with a star points at the right place
- **WHEN** `sqlc generate` runs with a database in `invalid_table_alias/postgresql/`, on a query whose line 2 is `SELECT  *` and whose line 4 is `WHERE   p.id = $1`, where no table has the alias `p`
- **THEN** it exits non-zero, and stderr is exactly:
  ```
  # package querytest
  query.sql:4:9: missing FROM-clause entry for table "p"
  ```

#### Scenario: A star that cannot be expanded fails
- **WHEN** `sqlc generate` runs with a database in `star_expansion_failed/postgresql/pgx/`, whose query PostgreSQL accepts but whose `*` pgc cannot expand
- **THEN** it exits non-zero, and stderr is exactly the committed `stderr.txt`, unmodified, which holds `query.sql:1:1: star expansion failed for query`

#### Scenario: Existing cases generate the same code
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs with PostgreSQL available, which runs every committed case and gives every query set a managed database
- **THEN** every case passes. Cases that already ran with a database keep their expected files, and cases that ran only without one have expected files generated with a database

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
The file written by `gen.json` SHALL keep every field it had before the core analyzer was removed, including `type_expr` on columns and `name` on parameters. `type_expr` SHALL always be `null` and the parameter `name` always empty, as they already are with the default analyzer. `is_sqlc_slice` on columns SHALL stay as well, and SHALL always be `false`.

#### Scenario: JSON output is byte-identical
- **WHEN** `sqlc generate` runs in `codegen_json/`, a PostgreSQL config with `gen.json`
- **THEN** `gen/codegen.json` matches the committed file byte for byte, and every column in it has `"type_expr": null` and `"is_sqlc_slice": false`

### Requirement: The repository carries no second analyzer
The repository SHALL hold no SQLite-backed catalog, no analyzer built on one, no switch that selects one, and no test context for one. The list of PostgreSQL's built-in functions and system tables SHALL stay, because the default analyzer reads it.

#### Scenario: Nothing of the core analyzer is left
- **WHEN** `go list ./internal/core/...` runs, the `go.mod` files are read, and the repository outside `openspec/` is searched for `WithCoreAnalysis` and `SQLC_TEST_CORE`
- **THEN** the only package listed is `internal/core/seed`, no module requires `github.com/ncruces/go-sqlite3`, and the search has no matches

### Requirement: A database is required
A query set without `database` SHALL fail in `generate`, `compile`, `diff` and `vet` before any query is analyzed. No flag, config option or environment variable SHALL select another analyzer. `parse`, `fmt` and `createdb` SHALL be unaffected. When the database cannot be reached, the command SHALL fail with the connection error. A scenario in any spec whose config shows no `database` is run with one, unless it says otherwise.

#### Scenario: No database configured
- **WHEN** `sqlc generate` runs on a version 2 config with one `postgresql` query set that has `schema.sql`, `query.sql` and `gen.go`, but no `database`
- **THEN** it exits 1, writes no file, and stderr is exactly:
  ```
  error creating compiler: no database configured: set database.uri to a PostgreSQL database with your schema applied, or set database.managed to true
  ```

#### Scenario: The database is not running
- **WHEN** `sqlc generate` runs on the same config with `database.uri: postgres://u:p@localhost:5999/x`, and nothing listens on that port
- **THEN** it exits 1, writes no file, and stderr reports ``failed to connect to `user=u database=x` `` at the position of each query

### Requirement: The user applies the schema to a database given by URI
With `database.uri`, pgc SHALL NOT create, migrate or otherwise change the database. The behaviour of `database.managed: true` SHALL stay as it is: pgc creates a database on the configured server and loads the schema files into it.

#### Scenario: Migrations were not applied
- **WHEN** `sqlc generate` runs with `database.uri` pointing at an empty database, a `schema.sql` that creates `authors`, and a query `SELECT * FROM authors`
- **THEN** it exits 1, stderr reports `relation "authors" does not exist`, and the database is still empty

### Requirement: PostgreSQL's types are merged with pgc's own
With a database, parameters and computed result columns SHALL have the type PostgreSQL reports, unless that is `any`. A column read from a table or view SHALL keep its type from the schema files, also as the first column in `coalesce`, and a cast the type it names. If a query embeds a table with several columns through `sqlc.embed`, every result column SHALL keep the type pgc works out itself.

#### Scenario: An expression gets PostgreSQL's type
- **WHEN** `sqlc generate` runs in `coalesce_as/postgresql/pganalyze/`, whose query is `SELECT bar, coalesce(sum(baz), 0) as quantity FROM foo GROUP BY 1`
- **THEN** the generated field is `Quantity pgtype.Numeric`, not `Quantity any`

#### Scenario: A table column keeps the type from the schema files
- **WHEN** `sqlc generate` runs with a database in `overrides_decimal_package/postgresql/`, whose config overrides `pg_catalog.numeric`, on `CREATE TABLE prices (id bigint PRIMARY KEY, amount numeric NOT NULL);` and `SELECT * FROM prices WHERE id = $1`
- **THEN** `GetPrice` returns the model `Price`, whose field is `Amount decimal.Decimal`, although PostgreSQL calls the type `numeric`

#### Scenario: Embeds are kept
- **WHEN** `sqlc generate` runs with a database in `sqlc_embed/postgresql/pgx/`, on `SELECT sqlc.embed(users), (SELECT count(*) FROM users) AS total_count FROM users` and the other committed queries
- **THEN** the generated code is the committed golden, unmodified

### Requirement: Names and nullability come from the query and schema files
With a database, the names of parameters and result columns, the effect of `sqlc.narg`, and nullability SHALL be worked out in memory from the query and the schema files, as before. If that yields a different number of columns than PostgreSQL reports, and the query has no `sqlc.embed`, PostgreSQL's columns SHALL be used. A column of a table is then not null if the table declares it so, and every other column is nullable.

#### Scenario: A computed column keeps pgc's name
- **WHEN** `sqlc generate` runs with a database in `coalesce/postgresql/pgx/v5/`, on `SELECT bar, bat, coalesce(bar, bat) FROM foo`
- **THEN** the third field of `CoalesceStringColumnsRow` is `Bar_2 string`, although PostgreSQL names the column `coalesce`

#### Scenario: A view column keeps the nullability of its source
- **WHEN** `sqlc generate` runs with a database in `create_view/postgresql/`, where `first_view` selects `val text not null` from `foo`
- **THEN** `GetFirst` returns `[]string`, although PostgreSQL marks every view column as nullable

#### Scenario: sqlc.narg makes a parameter nullable
- **WHEN** `sqlc generate` runs with a database in `sqlc_narg/postgresql/pgx/v5/`
- **THEN** the generated code is the committed golden, unmodified

### Requirement: The old analysis options have no effect
A config SHALL still be accepted with `analyzer.database` or `strict_function_checks` in a query set. No value of these options SHALL change the generated code, the errors or anything else pgc prints, and pgc SHALL NOT warn about them.

#### Scenario: The old opt-out does not replace a database
- **WHEN** `sqlc generate` runs on a version 2 config with one `postgresql` query set that has `analyzer.database: false` and no `database`
- **THEN** it exits 1, writes no file, and stderr is exactly:
  ```
  error creating compiler: no database configured: set database.uri to a PostgreSQL database with your schema applied, or set database.managed to true
  ```

#### Scenario: The old opt-out next to a database is ignored
- **WHEN** `sqlc generate` runs on a config with a `database` and `analyzer.database: false`, and a query with `LIMIT $1`
- **THEN** it exits 0, prints nothing to stderr, and the `LIMIT` parameter is `int64`, the type PostgreSQL reports, as it is with `true` or without the option

#### Scenario: A config with strict_function_checks still generates
- **WHEN** `sqlc generate` runs with a database in `sqlc_narg/postgresql/stdlib/`, whose `sqlc.json` sets `"strict_function_checks": true`
- **THEN** it exits 0, prints nothing to stderr, and the generated code is the committed golden, unmodified

#### Scenario: An unknown function fails with PostgreSQL's error
- **WHEN** `sqlc generate` runs with a database in `strict_function_checks/postgresql/`, whose query calls `doesntexist()`, with `strict_function_checks` set to `true`, set to `false` or left out
- **THEN** it exits non-zero, and stderr is exactly:
  ```
  # package querytest
  query.sql:2:8: function doesntexist() does not exist
  ```

### Requirement: sqlc.slice is not supported
A query that calls `sqlc.slice` SHALL fail in `generate`, `compile`, `diff` and `vet` with the error for an unknown `sqlc.*` function, at the position of the call. Nothing SHALL be generated. A list is passed as an array parameter instead, with `= ANY(...)`.

#### Scenario: A query with sqlc.slice fails
- **WHEN** `sqlc generate` runs with a database in `sqlc_slice/postgresql/pgx/`, whose two queries hold `AND id IN (sqlc.slice(favourites))` on line 3 and `AND id IN (sqlc.slice('favourites'))` on line 7
- **THEN** it exits 1, writes no file, and stderr is exactly:
  ```
  # package querytest
  query.sql:3:14: function "sqlc.slice" does not exist
  query.sql:7:14: function "sqlc.slice" does not exist
  ```

#### Scenario: A list is passed with ANY
- **WHEN** `sqlc generate` runs with a database in `query_parameter_limit_to_two/postgresql/`, on `DELETE FROM authors WHERE id = ANY(sqlc.arg(ids)::bigint[]) AND name = $1`, where `id` is `BIGSERIAL`
- **THEN** it exits 0, the generated SQL holds `WHERE id = ANY($2::bigint[]) AND name = $1`, and the method is `DeleteAuthors(ctx context.Context, name string, ids []int64) error`
