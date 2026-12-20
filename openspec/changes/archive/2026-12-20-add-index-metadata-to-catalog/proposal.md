# Proposal

## Why

sqlc's catalog keeps no record of a schema's indexes. The PostgreSQL parser reads `CREATE INDEX`, and PRIMARY KEY and UNIQUE constraints, but the catalog throws them away. The next planned feature is a `sqlc vet` lint that flags a `SELECT ... WHERE a = ?` when no index serves it (in practice, no non-partial B-tree index leads with `a`). That lint has to ask the catalog which indexes a table has. This change makes the in-memory catalog record them. It uses a small, engine-agnostic shape, sized for that lint, which can be proposed to upstream sqlc and grown by additive fields.

## What Changes

- **New `catalog.Index` type** (with `catalog.IndexKey`) in `internal/sql/catalog`, held by each table as `Table.Indexes`. Its fields:
  - name
  - ordered key parts (a column, or an expression marked by an empty column)
  - unique
  - primary
  - access method
  - partial (has a `WHERE` predicate)

  Only PostgreSQL fills it.
- **Explicit indexes:** `CREATE [UNIQUE] INDEX [IF NOT EXISTS]` on a known table adds an index. An unnamed one is named `<table>_<columns>_idx`.
- **Implicit indexes:** PRIMARY KEY and UNIQUE constraints add an index, column-level and table-level, in `CREATE TABLE` (typed tables included), in `ALTER TABLE ... ADD CONSTRAINT`, and on a column added by `ALTER TABLE ... ADD COLUMN`. Each takes the constraint's name, else `<table>_pkey` or `<table>_<columns>_key`.
- **Maintenance:** `DROP INDEX [IF EXISTS] name [, ...]` in a schema file removes the named indexes (no error for an unknown one). Indexes go with their table (`DROP TABLE`, `DROP SCHEMA`, `RENAME TO`, `SET SCHEMA`). `RENAME COLUMN` renames key columns, and `DROP COLUMN` drops the indexes keyed on the column.
- **Almost nothing visible changes.** There is no new error, no plugin field and no index in any output, and `internal/compiler` does not change. The parser now returns `DROP INDEX` as a statement in every file, so a **named** `DROP INDEX` in a query file generates an `:exec`-style method, as a named `DROP TABLE` does; it also appears in `sqlc analyze` output (no columns or parameters) and is checked by `vet` rules. An unnamed one is still ignored (the user chose this over a compiler change). No committed test case or example holds a `DROP INDEX`. `sqlc fmt` keeps a `DROP INDEX` as written. `ALTER INDEX ... RENAME`, `RENAME CONSTRAINT` and `COMMENT ON INDEX` are still skipped everywhere, as before. `sqlc parse` (beta) also prints `DROP INDEX`, a `CREATE TABLE`'s PRIMARY KEY / UNIQUE constraints, `ADD CONSTRAINT` subcommands and an added column's constraint.
- **Smaller than round 1.** The round-1 implementation in the working tree is stripped back: EXCLUDE, the extra fields, three of the four new statement nodes, the PostgreSQL naming port and the four new errors are removed. Everything deferred is listed in design.md, "Deferred features (TODO)", with how sqlc behaves meanwhile.
- **Testing:** a catalog unit test pins the recorded indexes, because no sqlc output shows them. One end-to-end case, on the pgx/v5 driver, pins that a schema and a query file full of index DDL generate the same code as sqlc before the change, plus one method for the named `DROP INDEX`.

Engines: only **PostgreSQL** is supported, and only it fills `Table.Indexes`. The struct also fits what MySQL, SQLite, SQL Server and the other engines upstream sqlc supports report (design.md, Decision 2). A config naming a removed engine still fails with `error creating compiler: unknown engine: <engine>`.

Out of scope: the lint itself; the analysis core catalog (`SQLCEXPERIMENT=coreanalyzer`, `sqlc analyze`); and everything in design.md's TODO list, including renames, `DROP CONSTRAINT`, `COMMENT ON INDEX`, EXCLUDE, the INCLUDE and NULLS NOT DISTINCT fields, PostgreSQL's exact naming rules and the errors for invalid index DDL.

## Capabilities

### New Capabilities
- `catalog-indexes`: what the in-memory catalog records about indexes (the engine-agnostic shape, explicit and implicit indexes, simple names) and which DDL keeps that record current.

### Modified Capabilities
- None.

## Impact

- `internal/sql/ast`:
  - `CreateTableStmt.Constraints`
  - the `AT_AddConstraint` subtype and `AlterTableCmd.Constraint` (for `ADD CONSTRAINT` and `ADD COLUMN`)
  - the `DropIndexStmt` statement node, plus its `astutils` walk and rewrite cases
  - the `ConstrTypePrimary` / `ConstrTypeUnique` constants

  `IndexStmt`, `IndexElem` and `Constraint` are unchanged.
- `internal/engine/postgresql/parse.go` (`translate`): it keeps CREATE TABLE's, `ADD CONSTRAINT`'s and `ADD COLUMN`'s PRIMARY KEY / UNIQUE constraints, and returns `DROP INDEX` as a `DropIndexStmt`. `convert.go` is unchanged. The unit test `catalog_index_test.go` lives in this package.
- `internal/sql/catalog`: the new types, `createIndex`, `dropIndex`, constraint indexes, and small changes to `catalog.go` and `table.go`.
- Tests: one new end-to-end case, `internal/endtoend/testdata/ddl_create_index/postgresql/pgx/v5/`, and the seven round-1 error cases are removed. No existing golden changes.
- Generated code and query output: a named `DROP INDEX` in a user's query file gains a method on the next `sqlc generate`, appears in `sqlc analyze` output, and is checked by `vet` rules.
- `internal/compiler`, `internal/core`, `internal/cmd`, `internal/sql/sqlerr`, `protos/`, `internal/codegen` and `docs/` do not change.
