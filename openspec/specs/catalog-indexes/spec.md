# catalog-indexes Specification

## Purpose

Defines what sqlc's in-memory catalog records about a schema's indexes, explicit and implied by PRIMARY KEY and UNIQUE constraints, and which DDL keeps that record current. The shape is engine-agnostic and sized for a first lint: a `SELECT ... WHERE a = ?` should be served by an index. Only PostgreSQL fills it. Indexes are internal: no sqlc output shows them and no new error reports them, so scenarios marked "(catalog unit test)" build the PostgreSQL catalog from the statements listed, parsed as sqlc parses a schema file, and read the table's `Indexes`. A scenario without the marker is one sqlc run. A named `DROP INDEX` in a query file now generates a method; every index statement sqlc does not handle keeps exactly the behaviour it had before this change.

## Requirements

### Requirement: CREATE INDEX records an index on its table
A `CREATE [UNIQUE] INDEX` on a table the catalog holds SHALL append one index to that table. It records the name, the key parts in order, `Unique`, the access method in lower case (`btree` when none is written), and `Partial` (the statement has a `WHERE` clause). A key part is a column, or an expression whose column is empty. A parenthesized single column (`((email))`) counts as that column.

#### Scenario: Recorded fields of explicit indexes (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE users (id bigint NOT NULL, email text, name text, deleted_at timestamptz);`, `CREATE INDEX users_email_name_idx ON users (email, name);`, `CREATE UNIQUE INDEX users_lower_email_idx ON users (lower(email));`, `CREATE INDEX users_name_hash ON users USING HASH (name);`, `CREATE INDEX users_live_idx ON users ((email)) WHERE deleted_at IS NULL;`
- **THEN** table `users` holds, in order:
  - `users_email_name_idx`: keys `email`, `name`; not unique; method `btree`; not partial
  - `users_lower_email_idx`: one expression key (empty column); unique; method `btree`; not partial
  - `users_name_hash`: key `name`; method `hash`
  - `users_live_idx`: key `email`; method `btree`; partial

### Requirement: Unnamed indexes get a simple PostgreSQL-style name
An index with no written name SHALL be named `<table>_<columns>_<label>`. `<columns>` joins the key column names with `_`, and an expression key contributes `expr`. `<label>` is `idx` for `CREATE INDEX` and `key` for a UNIQUE constraint. A primary key is named `<table>_pkey`. A constraint with a written name uses that name. Names are not truncated to 63 bytes and get no number when already taken.

#### Scenario: Chosen names (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE t (id int PRIMARY KEY, a int UNIQUE, b int, CONSTRAINT t_ab_uq UNIQUE (a, b));`, `CREATE INDEX ON t (a, b);` and `CREATE INDEX ON t (lower(b::text));`
- **THEN** table `t` holds, in order, indexes named `t_pkey`, `t_a_key`, `t_ab_uq`, `t_a_b_idx` and `t_expr_idx`

### Requirement: A name already recorded is not recorded again
A `CREATE INDEX` naming an index that the table's schema already holds SHALL record nothing and report no error, with or without `IF NOT EXISTS`. A `CREATE INDEX` on a table the catalog does not hold SHALL be ignored.

#### Scenario: Repeated name and unknown table (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE users (id bigint NOT NULL, email text);`, `CREATE INDEX users_email_idx ON users (email);`, `CREATE UNIQUE INDEX IF NOT EXISTS users_email_idx ON users (id);` and `CREATE INDEX audit_at_idx ON audit (at);`
- **THEN** every statement applies without an error, and table `users` holds exactly one index, `users_email_idx` with key `email`, not unique

### Requirement: PRIMARY KEY and UNIQUE in CREATE TABLE create indexes
PRIMARY KEY and UNIQUE constraints in `CREATE TABLE` SHALL append indexes in the order written: unique, primary for a primary key, method `btree` unless named, keyed on the constraint's columns. This includes typed tables (`CREATE TABLE t OF type (PRIMARY KEY (id))`). Column-level ones merge as the next requirement says. EXCLUDE, CHECK, FOREIGN KEY and NOT NULL constraints add no index.

#### Scenario: Constraint indexes in CREATE TABLE (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE memberships (CONSTRAINT memberships_pk PRIMARY KEY (org_id, user_id), org_id int, user_id int, email text UNIQUE, during tsrange, EXCLUDE USING gist (during WITH &&), CHECK (org_id > 0));`, `CREATE TYPE person AS (id int, name text);` and `CREATE TABLE people OF person (PRIMARY KEY (id));`
- **THEN** table `memberships` holds, in order, `memberships_pk` (keys `org_id`, `user_id`; unique; primary; method `btree`) and `memberships_email_key` (key `email`; unique; not primary), and table `people` holds `people_pkey` (key `id`; unique; primary)

### Requirement: Key constraints written on one column become one index
In `CREATE TABLE` and `ADD COLUMN`, all PRIMARY KEY and UNIQUE constraints on one column SHALL become one index, whatever their deferrability or `NULLS [NOT] DISTINCT`: primary if any is the PRIMARY KEY, named after the winner (the PRIMARY KEY, else the first written) or, if it is unnamed, the first name written. Table-level duplicates are recorded separately.

#### Scenario: Key constraints written on one column (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE t (a int PRIMARY KEY UNIQUE, b int UNIQUE UNIQUE, c int CONSTRAINT x UNIQUE CONSTRAINT y UNIQUE);`, `CREATE TABLE s (id int CONSTRAINT u UNIQUE PRIMARY KEY);`, `CREATE TABLE r (id int);` and `ALTER TABLE r ADD COLUMN e int UNIQUE PRIMARY KEY;`
- **THEN** table `t` holds, in order, `t_pkey` (key `a`; unique; primary), `t_b_key` (key `b`) and `x` (key `c`); table `s` holds only `u` (key `id`; unique; primary); and table `r` holds only `r_pkey` (key `e`; unique; primary)

### Requirement: ALTER TABLE ADD CONSTRAINT creates indexes
`ALTER TABLE ... ADD [CONSTRAINT name] PRIMARY KEY (...)` and `... UNIQUE (...)` on a table the catalog holds SHALL append the index the same constraint would add in `CREATE TABLE`. `ADD CONSTRAINT ... USING INDEX`, other constraint kinds, and an `ALTER TABLE` on a table the catalog does not hold whose only subcommands add constraints SHALL be ignored without an error.

#### Scenario: Constraints added after the table (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE public.authors (id integer NOT NULL, name text NOT NULL);`, `ALTER TABLE ONLY public.authors ADD CONSTRAINT authors_pkey PRIMARY KEY (id);`, `ALTER TABLE authors ADD UNIQUE (name);`, `CREATE UNIQUE INDEX authors_name_uidx ON authors (name);`, `ALTER TABLE authors ADD CONSTRAINT authors_name_uq UNIQUE USING INDEX authors_name_uidx;`, `ALTER TABLE authors ADD CHECK (id > 0);` and `ALTER TABLE missing ADD PRIMARY KEY (id);`
- **THEN** every statement applies without an error, and table `authors` holds, in order, `authors_pkey` (key `id`; primary), `authors_name_key` (key `name`; unique) and `authors_name_uidx` (key `name`; unique)

### Requirement: ALTER TABLE ADD COLUMN with PRIMARY KEY or UNIQUE creates an index
`ALTER TABLE ... ADD [COLUMN] c type` with a column-level `PRIMARY KEY` or `UNIQUE` SHALL append the index that column would get in `CREATE TABLE`, keyed on `c`. Several such constraints on the column merge as in `CREATE TABLE`. A column that `IF NOT EXISTS` skips adds no index. NOT NULL handling is unchanged.

#### Scenario: Columns added with constraints (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE users (id bigint NOT NULL, name text);`, `ALTER TABLE users ADD COLUMN code text PRIMARY KEY;`, `ALTER TABLE users ADD COLUMN email text UNIQUE;`, `ALTER TABLE users ADD COLUMN slug text CONSTRAINT users_slug_uq UNIQUE;`, `ALTER TABLE users ADD COLUMN IF NOT EXISTS name text UNIQUE;` and `ALTER TABLE users ADD COLUMN plain int;`
- **THEN** table `users` holds, in order, `users_pkey` (key `code`; unique; primary), `users_email_key` (key `email`; unique) and `users_slug_uq` (key `slug`; unique), and no index on `name` or `plain`

### Requirement: DROP INDEX removes indexes
In a schema file, `DROP INDEX [CONCURRENTLY] [IF EXISTS] name [, ...]` SHALL remove each named index from the table that holds it. A name resolves in its written schema, else in the default schema. A name the catalog does not hold SHALL be skipped without an error, with or without `IF EXISTS`. An index a constraint implies is removed like any other.

#### Scenario: Dropping indexes (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE users (id int PRIMARY KEY, email text UNIQUE, name text);`, `CREATE INDEX users_name_idx ON users (name);`, `CREATE INDEX users_email_name_idx ON users (email, name);`, `CREATE SCHEMA archive;`, `CREATE TABLE archive.logs (at timestamptz);`, `CREATE INDEX logs_at_idx ON archive.logs (at);`, `DROP INDEX users_name_idx, missing_idx;`, `DROP INDEX IF EXISTS gone_idx;`, `DROP INDEX CONCURRENTLY users_email_name_idx;`, `DROP INDEX users_pkey;` and `DROP INDEX archive.logs_at_idx;`
- **THEN** every statement applies without an error, table `users` holds exactly one index, `users_email_key`, and table `archive.logs` holds none

### Requirement: Indexes follow their table
A table's indexes SHALL go with it: `DROP TABLE` and `DROP SCHEMA ... CASCADE` remove them, and `ALTER TABLE ... RENAME TO` and `ALTER TABLE ... SET SCHEMA` keep them, with their names unchanged.

#### Scenario: Drop, rename and move (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE a (id int PRIMARY KEY);`, `DROP TABLE a;`, `CREATE TABLE a (id int);`, `CREATE TABLE users (id int PRIMARY KEY);`, `ALTER TABLE users RENAME TO accounts;`, `CREATE SCHEMA archive;` and `ALTER TABLE accounts SET SCHEMA archive;`
- **THEN** table `a` holds no index, and table `archive.accounts` holds one index, `users_pkey`

### Requirement: Renaming a column renames its index keys
`ALTER TABLE ... RENAME COLUMN old TO new` SHALL rename `old` to `new` in every key of the table's indexes. Expression keys are not rewritten.

#### Scenario: Renamed key column (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE users (id int PRIMARY KEY, email text UNIQUE);`, `CREATE INDEX users_email_id_idx ON users (email, id);` and `ALTER TABLE users RENAME COLUMN email TO mail;`
- **THEN** table `users` holds `users_pkey` (key `id`), `users_email_key` (key `mail`) and `users_email_id_idx` (keys `mail`, `id`), with their names unchanged

### Requirement: Dropping a column drops the indexes keyed on it
`ALTER TABLE ... DROP COLUMN c` SHALL remove every index of the table with `c` among its key columns, even when the index has other keys. Other indexes stay.

#### Scenario: Indexes on a dropped column (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE users (id int PRIMARY KEY, email text UNIQUE, name text);`, `CREATE INDEX users_email_name_idx ON users (email, name);`, `CREATE INDEX users_name_idx ON users (name);` and `ALTER TABLE users DROP COLUMN email;`
- **THEN** table `users` holds, in order, `users_pkey` and `users_name_idx`

### Requirement: A named DROP INDEX in a query file generates a method
`Parse` SHALL return `DROP INDEX` as a statement in every file. In a query file, a `DROP INDEX` under a `-- name: X :exec` comment SHALL generate a method `X` with no parameters and no result, as a named `DROP TABLE` does, and SHALL change no index. A `DROP INDEX` with no `-- name:` comment SHALL generate nothing. The rest of the file SHALL generate as before this change.

#### Scenario: Index DDL in a schema and in a query file
- **WHEN** `sqlc generate` runs in `ddl_create_index/postgresql/pgx/v5/`, a PostgreSQL config with `"sql_package": "pgx/v5"`, whose schema.sql holds `CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, name text);`, `CREATE INDEX users_email_idx ON users (email);`, `CREATE UNIQUE INDEX ON users (lower(name)) WHERE name IS NOT NULL;`, `ALTER TABLE users ADD CONSTRAINT users_name_key UNIQUE (name);`, `ALTER INDEX users_email_idx RENAME TO users_mail_idx;`, `COMMENT ON INDEX users_mail_idx IS 'lookup';`, `ALTER TABLE users RENAME CONSTRAINT users_name_key TO users_name_uq;`, `ALTER TABLE users DROP CONSTRAINT users_name_uq;`, `ALTER TABLE users ADD COLUMN slug text UNIQUE;` and `DROP INDEX users_mail_idx;`, and whose query.sql holds `-- name: GetUser :one` / `SELECT id, email FROM users WHERE email = $1;`, `-- name: DropEmailIndex :exec` / `DROP INDEX users_email_idx;`, an unnamed `DROP INDEX IF EXISTS users_name_idx;`, `-- name: RenameEmailIndex :exec` / `ALTER INDEX users_email_idx RENAME TO users_mail_idx;`, `-- name: RenamePkey :exec` / `ALTER TABLE users RENAME CONSTRAINT users_pkey TO users_pk;` and `-- name: CommentEmailIndex :exec` / `COMMENT ON INDEX users_email_idx IS 'lookup';`
- **THEN** it succeeds; `go/query.sql.go` declares `GetUser` and `func (q *Queries) DropEmailIndex(ctx context.Context) error`, whose SQL constant is `-- name: DropEmailIndex :exec` followed by `DROP INDEX users_email_idx`, and nothing for the unnamed `DROP INDEX` or the three skipped queries; `go/db.go` is byte-identical to what sqlc generated for the same input before this change, `go/models.go` is not written, because no query needs a shared type (spec go-models-file), and `go/query.sql.go` differs from it only by the `dropEmailIndex` constant and the `DropEmailIndex` method

### Requirement: Index DDL sqlc does not handle behaves as before
`ALTER INDEX ... RENAME`, `ALTER TABLE ... RENAME CONSTRAINT` and `COMMENT ON INDEX` SHALL behave exactly as before this change in every file: the parser skips them, so they change no index, raise no error, generate no code and leave `sqlc fmt` output as it was. `ALTER TABLE ... DROP CONSTRAINT` SHALL leave indexes unchanged.

#### Scenario: Skipped index DDL (catalog unit test)
- **WHEN** the catalog is built from `CREATE TABLE users (id int PRIMARY KEY, email text);`, `CREATE INDEX users_email_idx ON users (email);`, `ALTER INDEX users_email_idx RENAME TO users_mail_idx;`, `COMMENT ON INDEX users_email_idx IS 'lookup';`, `ALTER TABLE users RENAME CONSTRAINT users_pkey TO users_pk;` and `ALTER TABLE users DROP CONSTRAINT users_pkey;`
- **THEN** every statement applies without an error, and table `users` holds, in order, `users_pkey` (key `id`; unique; primary) and `users_email_idx` (key `email`), with their names unchanged

### Requirement: Recording indexes changes no other output
Apart from a named `DROP INDEX` in a query file, recording indexes SHALL NOT change generated code (nullability included), the plugin request, errors, or `analyze` output, nor `vet` output unless a package lists a `pgc/index/` rule. No new error is raised. `sqlc fmt` keeps a `DROP INDEX` as written and formats the statement after it. `sqlc parse` (beta) also prints `DROP INDEX`, `CREATE TABLE` constraints, `AddConstraint` subcommands and an `AddColumn` constraint.

#### Scenario: Existing cases are unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` and `go test ./internal/endtoend -run TestFormat` run after the change
- **THEN** every existing case passes against its committed golden output, and no existing golden file is modified, including `primary_key_later`, `pg_dump`, `ddl_alter_table_index`, `ddl_alter_table_drop_constraint`, `ddl_create_table_include`, `ddl_create_table_like` and `codegen_json`
