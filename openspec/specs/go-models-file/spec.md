# go-models-file Specification

## Purpose

Defines which enums and table structs pgc's Go generator writes to the models file (`models.go` by default), when it writes that file at all, and how the `omit_unused_structs` option is treated.

## Requirements

### Requirement: The models file holds only types queries need
The Go generator SHALL write to a query set's models file only the enums its own generated code refers to, the structs of tables whose full row a query returns, and the structs of tables named in `sqlc.embed`. An enum counts as referred to when it is the type of a parameter, a result column or a field of a kept struct, also as a nullable type, a pointer or an array element. Types are matched by their Go name.

#### Scenario: Unused tables and enums are left out
- **WHEN** `sqlc generate` runs in `omit_unused_structs/postgresql/stdlib`, whose schema and queries hold `unused_enum`, `unused_table` with its `unused_table_enum`, tables read by single columns, tables read by `SELECT *`, and a table read by `sqlc.embed`
- **THEN** `go/models.go` declares the structs `ArrayEnumTable`, `QueryParamEnumTable`, `QueryReturnFullTable` and `QuerySqlcEmbedTable`, and every enum except `UnusedEnum` and `UnusedTableEnum`
- **AND** it declares no struct for `unused_table`, `query_param_struct_enum_table`, `query_return_enum_table` or `query_return_struct_enum_table`

#### Scenario: Enums used only as array elements are kept
- **WHEN** `sqlc generate` runs on a query set whose `schema.sql` creates the enums `status`, `mood`, `role`, `level` and `unused`, and the tables `accounts (id bigint PRIMARY KEY, status status NOT NULL, roles role[] NOT NULL)`, `profiles (id bigint PRIMARY KEY, moods mood[] NOT NULL)` and `teams (id bigint PRIMARY KEY, levels level[] NOT NULL)`, and whose `query.sql` holds `ListByStatuses :many` / `SELECT id FROM accounts WHERE status = ANY($1::status[]);`, `GetMoods :one` / `SELECT moods FROM profiles WHERE id = $1;`, `SetRoles :exec` / `UPDATE accounts SET roles = $1 WHERE id = $2;` and `GetTeam :one` / `SELECT sqlc.embed(teams) FROM teams WHERE id = $1;`
- **THEN** `models.go` declares the enums `Status`, `Mood`, `Role` and `Level` and the struct `Team`, and neither `Unused`, `Account` nor `Profile`, and the generated package compiles

#### Scenario: Types that no generated code refers to after mapping are left out
- **WHEN** `sqlc generate` runs on a query set whose `schema.sql` creates the enum `status` and the tables `authors (id bigint PRIMARY KEY, name text NOT NULL, status status NOT NULL)` and `books (id bigint PRIMARY KEY, title text NOT NULL)`, whose config overrides the column `authors.status` with the Go type `string`, and whose `query.sql` holds `GetAuthor :one` / `SELECT * FROM authors WHERE id = $1;` and `ListTitles :many` / `SELECT books.* FROM authors LEFT JOIN books ON books.id = authors.id;`
- **THEN** `models.go` declares only `type Author struct { ID int64; Name string; Status string }`, and `query.sql.go` declares `ListTitlesRow` with nullable fields

### Requirement: Kept types are generated as before
A type that stays in the models file SHALL be generated exactly as when the file held every type: same file, name, fields, tags, comments, enum constants and helper methods. Queries that return the same full table row SHALL return the same struct. No other generated file SHALL change.

#### Scenario: Comments on kept types stay
- **WHEN** `sqlc generate` runs on a query set whose schema puts comments on the table `authors`, its column `name` and the enum `mood`, and whose queries return the full row of `authors` and a column of type `mood`
- **THEN** `models.go` declares `Author` and `Mood` with the same comments on the struct, the field and the enum type as before this change

#### Scenario: Queries share one struct
- **WHEN** `sqlc generate` runs in `build_tags/postgresql/stdlib`, whose `GetAuthor :one`, `ListAuthors :many` and `CreateAuthor :one` all return every column of `authors`
- **THEN** all three methods use the struct `Author`, and every generated file equals the golden committed before this change

### Requirement: The models file is written only when it holds a type
When no query of a query set needs an enum or a table struct, the Go generator SHALL NOT write the models file, whatever its configured name or path. It SHALL NOT delete a file left by an earlier run.

#### Scenario: No query needs a shared type
- **WHEN** `sqlc generate` runs in `copyfrom_default_sql_package`, whose schema holds the table `authors` and whose only query is `CreateAuthors :copyfrom` / `INSERT INTO authors (name, bio) VALUES ($1, $2);`
- **THEN** it exits 0 and writes `db/copyfrom.go`, `db/db.go` and `db/query.sql.go`, and no `db/models.go`

### Requirement: omit_unused_structs is accepted and ignored
A config that sets `omit_unused_structs` on a `gen.go` block, to `true` or `false`, SHALL load. The value SHALL have no effect on the generated files, and sqlc SHALL print nothing about it.

#### Scenario: true changes nothing
- **WHEN** `sqlc generate` runs in `omit_unused_structs/postgresql/stdlib`, whose config sets `"omit_unused_structs": true`
- **THEN** it exits 0, prints nothing to stderr, and writes the files committed before this change

#### Scenario: false is ignored
- **WHEN** `sqlc generate` runs on the schema, queries and config of `omit_unused_structs/postgresql/stdlib`, except that the config sets `"omit_unused_structs": false`
- **THEN** it exits 0, prints nothing to stderr, and writes the same files as with `true`

### Requirement: Name conflicts count only generated types
A table struct or enum that no query needs SHALL cause a name-conflict error only when its Go name, or for an enum also that name with the prefix `Null`, equals the name of a type the generated code uses. A conflict between two needed types, or between a query constant and a needed type, SHALL fail as before this change.

#### Scenario: An unused enum has the Go name of a used struct
- **WHEN** `sqlc generate` runs in `duplicate_go_names/enum`, where `schema.sql` creates the enum `foo` and the table `foos`, no column has the type `foo`, and `query.sql` holds `GetFoos :many` / `SELECT * FROM foos;`
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  # package 
  error generating code: struct name conflicts with enum name: Foo
  ```

#### Scenario: A query constant conflicts with a used enum
- **WHEN** `sqlc generate` runs in `duplicate_go_names/query_constant`, whose config sets `emit_exported_queries: true`, whose `schema.sql` creates the enum `foo`, and whose query `Foo :one` uses that enum
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  # package 
  error generating code: query constant name conflicts with enum name: Foo
  ```

#### Scenario: A query constant and an unused enum do not conflict
- **WHEN** `sqlc generate` runs with the same config and schema, and the query is `Foo :one` / `SELECT 1;`
- **THEN** it exits 0 and writes no models file
