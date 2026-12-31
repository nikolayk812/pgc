# Spec Delta

## REMOVED Requirements

### Requirement: The database can be opted out of for now
**Reason**: PostgreSQL is always required, so there is no in-memory analysis to select.
**Migration**: Set `database.uri` or `database.managed`. `analyzer.database` can stay in the config, but has no effect.

## MODIFIED Requirements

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

## ADDED Requirements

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

### Requirement: Misused sqlc.slice is reported
`sqlc.slice` SHALL be the only element of the `IN` list it appears in. Any other use in an `IN` list SHALL fail, also when PostgreSQL accepts the query.

#### Scenario: A slice next to a constant fails
- **WHEN** `sqlc generate` runs with a database, on `CREATE TABLE foo (id int NOT NULL);` and the query `-- name: ListFoo :many` / `SELECT id FROM foo WHERE id IN (0, sqlc.slice('ids'));`
- **THEN** it exits non-zero, writes no file, and stderr is exactly the following, apart from trailing spaces:
  ```
  # package querytest
  query.sql:2:36: expected ' IN' expr to consist only of sqlc.slice(ids); eg
  ```
