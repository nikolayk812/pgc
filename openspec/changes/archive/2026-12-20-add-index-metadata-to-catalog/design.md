# Design

## Context

See proposal.md, "Why". This is the rescoped, smaller version of the change, as approved. The first consumer is a `sqlc vet` lint that a `SELECT ... WHERE a = ?` is served by an index: in practice a non-partial B-tree (or hash) index whose leading key is `a`. The catalog needs to know which indexes exist and what their leading keys are. Nothing more is needed yet.

What the code does at HEAD (`4a6e057`):
- **Two catalogs.**
  - The legacy catalog (`internal/sql/catalog`, a Go struct tree `Catalog` → `Schema` → `Table` → `Column`) is what `generate`, `vet`, `compile` and `diff` build by default, through `compiler.parseCatalogLegacy` → `Catalog.Update`.
  - The analysis core (`internal/core`, SQLite-backed, used under `SQLCEXPERIMENT=coreanalyzer` and by `sqlc analyze`) keeps its own catalog.
- **One parser reads schema files and query files.**
  - The compiler calls the engine's `Parse` for both: `parseCatalogLegacy` and `parseCatalogCore` for schema files, `parseQueries` for query files.
  - `sqlc fmt` calls `ParseFile` and `sqlc parse` calls `Parse`.
  - A schema file can also be a query file, so the parser cannot tell the two apart from the text.
- **The PostgreSQL engine drops most index DDL** (`internal/engine/postgresql/parse.go`, `translate`):
  - `CREATE TABLE` is built by hand and keeps no constraints. It only reads PRIMARY KEY to set `ColumnDef.PrimaryKey` and `IsNotNull`.
  - `ALTER TABLE` `AT_AddConstraint` and `AT_DropConstraint` fall into `default: continue`, and `AT_AddColumn` keeps no constraints.
  - `DROP INDEX`, `ALTER INDEX ... RENAME`, `ALTER TABLE ... RENAME CONSTRAINT` and `COMMENT ON INDEX` hit the `return nil, errSkip` defaults of the `DropStmt`, `RenameStmt` and `CommentStmt` arms. A skipped statement is dropped together with its `-- name:` comment, from every file. So a named query holding one generates nothing, and `sqlc fmt` and `sqlc parse` never see it.
  - `CREATE INDEX` does get through, via `convert` → `convertIndexStmt` → `ast.IndexStmt`, and the catalog ignores it: `Catalog.Update` has no `*ast.IndexStmt` case.
- **The existing AST already carries almost everything:**
  - `ast.IndexStmt` has `Idxname`, `Relation`, `AccessMethod` (PostgreSQL's grammar fills in `btree` when none is written), `IndexParams` (a list of `ast.IndexElem` with `Name` or `Expr`), `WhereClause`, `Unique` and `IfNotExists`.
  - `ast.Constraint`, as filled by `convertConstraint`, has `Contype`, `Conname`, `Keys` (a list of `ast.String`), `AccessMethod` and `Indexname` (set by `USING INDEX`).
  - What is missing: a place for a `CREATE TABLE`'s constraints, for an `ADD CONSTRAINT` or `ADD COLUMN` constraint, and a `DROP INDEX` statement.
- **Formatting and walking skip the parts this change adds.**
  - `CreateTableStmt.Format` prints only its columns. `AlterTableCmd.Format` prints only `ADD COLUMN` / `DROP COLUMN` and `Def`.
  - HEAD's `astutils.Walk` walks only `CreateTableStmt.Name` and `AlterTableCmd.Newowner` / `Def`.
- **Round 1 is already built** in the working tree. It is larger than this design, and the tasks strip it back (Decision 9).

## Goals / Non-Goals

**Goals:**
- A small, engine-agnostic `Index` struct on the legacy catalog's `Table`. It is enough for the first lint and its next step, can be proposed upstream, and can grow by additive fields.
- Indexes come from `CREATE [UNIQUE] INDEX` and from PRIMARY KEY / UNIQUE in `CREATE TABLE`, `ALTER TABLE ... ADD CONSTRAINT` and `ALTER TABLE ... ADD COLUMN`. `DROP INDEX` removes them, and the cheap-to-follow table and column DDL keeps them current.
- No new error, and no change to `internal/compiler`: it stays byte-identical to `4a6e057`. The one output change is that a named `DROP INDEX` in a query file now generates a method (Decision 1). No new fields on `IndexStmt`, `IndexElem` or `Constraint`.

**Non-Goals:** everything in "Deferred features (TODO)" below.

## Decisions

### 1. Settled by the user (not reopened)
- **Engine-agnostic struct, PostgreSQL fills it.** One `Index` type that would also fit the engines upstream sqlc supports.
- **Indexes are for linting, not code generation.** In the user's words:
  - "ignore those! I need those indices for liting sqlc/pgc vet, not for code generation!!!"
  - "I don't need indices information in codegenerator!!!"

  So there is no plugin field and no new output (former Q1, "No, keep internal"). Two future directions, both out of scope here:
  - "in future I will drop everything from code generator except Go (and maybe JSON)"
  - "for context, I am going to drop support of plugins in future. Only Go code generation (maybe keep JSON max)"

  Both support keeping indexes out of plugin output.
- **Analysis core: later, as a follow-up** (former Q4).
- **`sqlc parse` gets no schema-mode flag** (former Q11, "No (Recommended)").
- **Rescope.** The user's words:
  - "I want to focus more on B-tree indices for now in Postgres"
  - on EXCLUDE: "For B-tree I don't need them"
  - "If we can simplify our model it is great. Just keep DB agnostic, but not overcomplicated"
  - on `IndexIncludingParams` / `NullsNotDistinct`: "I am not sure I need those fields for now! review fields what we want to keep. My first usage is pretty simple to require SELECT WHERE a=? to hit an index!"
  - "there is already IndexStmt in AST package, no neeed to add new field for now!"
  - "simplify a bit to have less code changes, and maybe create TODO list for some pushed back features. especially some nasty corner cases"
  - "most people create indices, not rename them often."
- **Answers to the rescope questions** (the plan was then approved, "Approve"):
  - **DROP INDEX (former Q13): "Parse it always".** The first answer, "Keep it now", came with a schema/query parse mode and an ~8-line compiler change. The user then said: "I don't want to change compiler file!". Told that, without a compiler change, `DROP INDEX` can be handled only if the parser always returns it, they chose "Parse it always", worded to them as: "No compiler change; catalog handles DROP INDEX. Named DROP INDEX queries now generate a method, like DROP TABLE does; fmt formats such files." They added: "I guess not many people have DROP INDEX in their queries with name !!! only in DML". This supersedes "Keep it now", and, for `DROP INDEX` only, the earlier "ignore those" for query files. So:
    - `Parse` returns a `DropIndexStmt` for every `DROP INDEX`, in schema and query files alike. `ParseSchema`, the parse mode, the `schemaParser` interface and the `internal/compiler/compile.go` change are removed; `internal/compiler` stays byte-identical to `4a6e057`.
    - `ALTER INDEX ... RENAME`, `ALTER TABLE ... RENAME CONSTRAINT` and `COMMENT ON INDEX` stay skipped in every file, as at HEAD, so "ignore those" still holds for them.
  - **ADD COLUMN ... UNIQUE / PRIMARY KEY (former Q14): "Keep it".** It is carried on the singular `AlterTableCmd.Constraint` (Decision 3).
  - **Tests (former Q12): "Unit test + 1 e2e (Recommended)"** (Decision 7).
  - **`sqlc fmt` check (former Q15): "Manual check once (Recommended)".** `sqlc fmt --diff` on the end-to-end case's query.sql is checked once by hand (task 6.4, Decision 7). No `fmt` case is committed.
- **Key constraints on one column: "Merge column-level (Recommended)".** PostgreSQL 16–19 (checked live on 16.16, 17.12, 18.7 and 19.0, identical) make one index of the PRIMARY KEY / UNIQUE constraints written on one column. So in `CREATE TABLE` and `ADD COLUMN`: the PRIMARY KEY wins, else the first written; an unnamed winner takes the first constraint name written. Table-level duplicates and pkey-first ordering stay TODO.
- **Deferrability: TODO.** The user: "we need a mechanism (in future for sqlc vet or pgc vet to tell that it does not support certain cases like deffered constraint, so vet result might be not accurate). For now let's move support of deffered to TODO". So the column merge ignores deferrability: every PRIMARY KEY / UNIQUE on one column becomes one index. The mechanism is in the TODO list.
- **WITHOUT OVERLAPS: "TODO only (Recommended)".** Listed in the TODO list.
- **NULLS NOT DISTINCT in the column merge: "TODO only".** PostgreSQL also keeps apart constraints whose `NULLS [NOT] DISTINCT` differs; sqlc merges them (TODO list).
- **End-to-end layout** (earlier rounds): upstream style, flat `ddl_*/postgresql/<driver>/` directories, so the change can be offered upstream.
- **Driver: pgx/v5.** The user: "btw, I am much more insterested in adding tests for pgx v5 driver than stdlib". The case lives at `ddl_create_index/postgresql/pgx/v5/` with `"sql_package": "pgx/v5"`, as `ddl_alter_table_index/postgresql/pgx/v5/` does. There is no stdlib variant, and the case keeps its name.

The earlier answers about errors (former Q3, "Clear conflicts only") and the round-1 test answers (errors-only visibility, seven merged error cases, the live PostgreSQL check, the `ColumnDef` refactor) are superseded by this rescope.

### 2. The struct

```go
// Index is an index on a table: one CREATE INDEX made, or one a PRIMARY KEY
// or UNIQUE constraint implies. The Table that holds it is its table.
type Index struct {
	Name    string     // the written name, the constraint's name, or a chosen one (Decision 5)
	Keys    []IndexKey // key parts in order; Keys[0] is the leading key
	Unique  bool       // also true for a primary key
	Primary bool       // the table's primary key
	Method  string     // access method, lower case: "btree", "hash", "gin", ...
	Partial bool       // the index has a WHERE predicate and covers only some rows
}

// IndexKey is one key part of an index.
type IndexKey struct {
	Column string // the key's column; "" when the key is an expression
}
```

`catalog.Table` gains `Indexes []*Index`, in the order they were created. The types go in `internal/sql/catalog/index.go`.

| Field | Why the lint needs it | PostgreSQL source | Other engines |
|---|---|---|---|
| `Name` | identifies the index in a lint message; `DROP INDEX` finds it by name | `IndexStmt.Idxname`, `Constraint.Conname`, or chosen | every engine names indexes (MySQL `PRIMARY`, SQLite `sqlite_autoindex_*`) |
| `Keys` / `Column` | the lint matches `WHERE a = ?` against the leading key; the order matters for multi-column indexes | `IndexElem.Name`; `Constraint.Keys` | universal |
| expression key (`Column == ""`) | an expression index on `lower(a)` must not count as an index on `a` | an `IndexElem.Expr` that is not a lone column ref | MySQL 8 functional indexes, SQLite expression indexes |
| `Unique` | next step: a `:one` query whose WHERE is a unique key needs no LIMIT | `IndexStmt.Unique`; PRIMARY KEY / UNIQUE | universal |
| `Primary` | next step: tell "covered by the primary key" from "covered by a secondary index" in lint messages | PRIMARY KEY | universal |
| `Method` | a GIN or GiST index does not serve `a = ?` the way a B-tree does | `IndexStmt.AccessMethod`; `Constraint.AccessMethod`, else `btree` | MySQL BTREE / HASH / FULLTEXT; SQL Server clustered / nonclustered |
| `Partial` | a partial index serves only queries that imply its predicate, so the lint must not count it | `IndexStmt.WhereClause` present (not nil and not `*ast.TODO`; the converter yields `*ast.TODO` when there is no WHERE) | SQLite partial indexes; SQL Server filtered indexes |

`IndexKey` is a struct with one field rather than a `[]string`, so per-key properties (ordering, collation, an expression tree) can be added later without reshaping the type. The fields dropped from round 1 are listed under "Deferred features (TODO)".

### 3. AST: reuse what exists, add four small pieces
- **No change** to `ast.IndexStmt`, `ast.IndexElem` or `ast.Constraint`. Round 1's `IndexStmt.IndexIncludingParams`, `IndexStmt.NullsNotDistinct`, `Constraint.Including` and `Constraint.NullsNotDistinct`, and the `convert.go` lines that set them, are removed.
- **`constr_type.go`**: constants `ConstrTypePrimary = 7` and `ConstrTypeUnique = 8`. They are numbered as PostgreSQL numbers them, which is what `convertConstraint` already stores. `ConstrTypeExclusion` is dropped.
- **`CreateTableStmt.Constraints []*Constraint`** (`json:"constraints,omitempty"`). It holds the PRIMARY KEY and UNIQUE constraints in the order written, table-level and column-level together. A column-level one is keyed on its column: its `Keys` holds that column's name.
  - The field is unavoidable, because HEAD's `CreateTableStmt` has nowhere to keep a constraint.
  - It is not `ColumnDef.Constraints`, because `ColumnDef.Format` prints that list and `Constraint` has no `Format`. Filling it could change how `sqlc fmt` renders `CREATE TABLE` in query files.
- **`AlterTableCmd`**:
  - A new subtype `AT_AddConstraint`, appended after `AT_SetNotNull` so existing numbers keep their values. `String()` gains `"AddConstraint"`.
  - A new field `Constraint *Constraint` (`json:"constraint,omitempty"`), singular, with two uses:
    - for `AT_AddConstraint`, the constraint the subcommand adds
    - for `AT_AddColumn`, the new column's merged PRIMARY KEY / UNIQUE constraint (D4), keyed on the column

    One field is enough: the column's PRIMARY KEY / UNIQUE constraints are merged into one (D4), as PostgreSQL merges `c int PRIMARY KEY UNIQUE` into one index.
  - It stays apart from `Def`, because sqlc types `Def` as `*ColumnDef`, where PostgreSQL's `def` is generic.
  - `AT_DropConstraint` and round 1's plural `Constraints` are removed. This settles the "why singular and plural??" question.
- **`DropIndexStmt`** (kept from round 1, `drop_index_stmt.go`): `DropIndexStmt{IfExists bool; Indexes []*TableName}` with `Tag` and `Pos()`. It is the one new statement node. `RenameIndexStmt`, `RenameConstraintStmt` and `CommentOnIndexStmt` are removed.
  - It gets **no `Format` method**: `sqlc fmt` already keeps such a statement as written (Decision 6), and a `Format` would only make `TestFormat` check one more rendering.
- **`astutils`**: `walk.go` and `rewrite.go` get only a `*ast.DropIndexStmt` case, walking `Indexes` as `DropTableStmt` walks its tables. They are required now that a query file can hold the node: the compiler walks every named query (`validate.FuncCall`, `rangeVars`, `findParameters`, the preprocessor), and `Walk` / `Apply` panic on an unknown node. HEAD's walkers do not descend into the new `CreateTableStmt` and `AlterTableCmd` fields, and DDL constraints hold no parameters or column references the compiler needs. Every other round-1 walker case is removed.

### 4. Converter
In `internal/engine/postgresql/parse.go` `translate`, with no parse mode: `Parse` and `ParseFile` read every file the same way.
- **`DROP INDEX`:** the `Node_DropStmt` `OBJECT_INDEX` arm builds an `ast.DropIndexStmt` (`IfExists: n.MissingOk`, each name via `parseRelation(obj).TableName()`), always. At HEAD it fell into the `errSkip` default.
- **Constraints**, which no `Format`, walker or generator reads (Decision 6):
  - `Node_CreateStmt`: in the existing `TableElts` loop, append each table-level `CONSTR_PRIMARY` / `CONSTR_UNIQUE` constraint via the existing `convertConstraint`. For each `ColumnDef`, append its merged constraint (below), if any, with `Keys` set to the column name. A single pass in `TableElts` order keeps the written order. `ColumnDef.PrimaryKey`, `IsNotNull` and the `primaryKey` map are untouched.
  - `Node_AlterTableStmt`:
    - `AT_AddConstraint` whose def is a `CONSTR_PRIMARY` / `CONSTR_UNIQUE` `Constraint` becomes `AlterTableCmd{Subtype: AT_AddConstraint, Constraint: convertConstraint(...)}`. Any other `AT_AddConstraint`, and every `AT_DropConstraint`, still falls into `continue`.
    - `AT_AddColumn` also sets `item.Constraint` to the column's merged constraint, keyed on the column. `IsNotNull` is computed as today, so a column-level PRIMARY KEY still marks the column NOT NULL, as at HEAD.
  - **Column merge** (Decision 1): a helper `columnKeyConstraint(col string, cons []*pg.Node) *ast.Constraint` merges all of the column's `CONSTR_PRIMARY` / `CONSTR_UNIQUE` constraints into one, or returns nil if there are none: `Contype` PRIMARY if any is, else UNIQUE; `Conname` the winner's (the PRIMARY KEY, else the first written), else the first name written; the winner's other fields. Deferrability and `NULLS [NOT] DISTINCT` are ignored, and the `DEFERRABLE` / `INITIALLY ...` attribute nodes need no handling (TODO list). Table-level constraints are not merged.
- Everything else is as at HEAD. That covers:
  - the `ALTER INDEX ... RENAME`, `RENAME CONSTRAINT` and `COMMENT ON INDEX` `errSkip` defaults
  - no `OfType`
  - `convert.go` unchanged

### 5. Catalog behaviour
In `internal/sql/catalog`:
- **`index.go`** holds the types from Decision 2, plus small helpers:
  - `newIndexKey(*ast.IndexElem) IndexKey`: when `Name` is set, that column; a lone single-field `ColumnRef` in `Expr` also counts as that column; anything else gives `Column: ""`.
  - `indexMethod(*string) string`: lower case, `btree` when nil or empty.
  - `indexName(table string, keys []IndexKey, label string) string`: `<table>_<cols>_<label>`, with `expr` for an expression key. A primary key is named `<table>_pkey`. Names are not truncated and get no number on collision: the lint does not depend on names, and the 63-byte and collision rules are deferred.
  - `(*Schema).hasIndex(name string) bool`.
  - `(*Catalog) createIndex(*ast.IndexStmt) error`:
    - an unknown schema or table → nil
    - a written name the schema already holds as an index → nil, with or without `IF NOT EXISTS`
    - otherwise append the index
\1  - `(*Catalog) dropIndex(*ast.DropIndexStmt) error`, kept from round 1 in reduced form:
    - each name resolves in its written schema, or else `c.DefaultSchema` (`public`)
    - the index with that name is removed from whichever table of that schema holds it, constraint-backed indexes (`t_pkey`, `t_a_key`) included
    - an unknown schema or name is skipped, with or without `IF EXISTS`
    - there is no error path
- **`catalog.go` `Update`** gets two cases: `*ast.IndexStmt` → `createIndex` and `*ast.DropIndexStmt` → `dropIndex`. Only schema files reach `Update`, so a `DROP INDEX` in a query file changes no index.
- **`table.go`**:
  - `Table.Indexes`.
  - `createTable` calls `tbl.addConstraintIndexes(stmt.Constraints)` before appending the table. Nothing can fail, so there is nothing to roll back.
  - `alterTable` applies subcommands in written order, as at HEAD:
    - `AT_AddConstraint` calls `addConstraintIndexes` with the one constraint.
    - `AT_AddColumn`, when `addColumn` actually added the column (not skipped by `IF NOT EXISTS`) and `cmd.Constraint` is set, does the same.
    - When every subcommand is `AT_AddConstraint` and the table is missing, it returns nil. HEAD ignored such a statement because it had no implemented subcommand. `isStmtImplemented` is unchanged.
  - `addColumn` reports whether it added the column. For example it returns `(bool, error)`, or the caller checks whether the column count grew.
  - `renameColumn` renames matching `Keys[].Column`.
  - `dropColumn` removes the indexes that have the column among their key columns.
  - `dropTable`, `dropSchema`, `renameTable` and `alterTableSetSchema` need nothing, because indexes live on the `Table`.
- **`sqlerr`**: no change, and no new error.
- **Accepted deviations in the implementation** (developer, review round 2):
  - `Partial` treats both nil and `*ast.TODO` as "no WHERE", because the converter yields `*ast.TODO` for a missing clause.
  - An unnamed index whose generated name is already taken is still recorded under that name. Only a written name is checked against existing indexes (see the naming corner cases).
  - The helper that ignores an `ALTER TABLE` on a missing table is named `onlyAddConstraints`, not `onlyConstraintCmds`.
  - There is no `getIndex`. `hasIndex` and `dropIndex` scan the schema's tables directly.

### 6. Query files: `DROP INDEX` is a query; no compiler change
Approved by the user (Decision 1, "Parse it always"). What reading the code at `4a6e057` shows:
- **A named `DROP INDEX`** (`-- name: X :exec`) now goes through `parseQuery` like `DROP TABLE` or `TRUNCATE`:
  - `validate.Cmd` accepts it: it checks only `:one` / `:many` / batch / `:copyfrom` against SELECT, INSERT, UPDATE and DELETE.
  - The legacy analysis finds no range vars, no parameters and no output columns (`sourceTables` and `outputColumns` have no arm for it, and `buildQueryCatalog` defaults to no `WITH`). The core path (`parseQueryCore`) prepares only SELECT / INSERT / UPDATE / DELETE, so it also yields no columns or parameters.
  - So the Go generator emits a constant holding the statement (`-- name: X :exec` then `DROP INDEX ...`) and `func (q *Queries) X(ctx context.Context) error` (with pgx/v5, a body calling `q.db.Exec(ctx, x)`), exactly as for a named `DROP TABLE`. With `:one` or `:many` the method has no result columns, as for any statement without them.
- **An unnamed `DROP INDEX`** in a query file is still ignored: `parseQuery` and `parseQueryCore` return `nil, nil` when the statement has no `-- name:`.
- **Query files never reach the catalog**, so a `DROP INDEX` there removes no index.
- **`sqlc fmt`** (`internal/cmd/fmt.go`): `DropIndexStmt` has no `Format`, so `ast.PrettyWithComments` prints only the terminator. `formatWithComments` treats the empty rendering as "no faithful rendering", and `formatStmt` falls back to the statement as written (trimmed, one `;`). There is no error, panic or corruption, so no fix is needed. What changes is that the `DROP INDEX` is now a block of its own: at HEAD its text merged into the next statement's segment, whose fingerprint then failed, so the next statement was kept as written too. Now the statement after a `DROP INDEX` is formatted like any other. `TestFormat` skips an empty rendering ("statement has no faithful rendering").
- **`sqlc parse`** now prints a `DropIndexStmt` for each `DROP INDEX`.
- **Existing goldens:** `git grep -il 'drop index' 4a6e057 -- internal/endtoend/testdata examples` finds nothing, so no committed schema or query file holds a `DROP INDEX`, and no existing golden changes.
- **Unchanged:** `ALTER INDEX ... RENAME`, `RENAME CONSTRAINT` and `COMMENT ON INDEX` stay in their `errSkip` defaults and are dropped from every file with their `-- name:` comment, as at HEAD. `CREATE INDEX` was already a real statement at HEAD and its AST does not change. `CREATE TABLE` gains a list that no `Format`, walker or generator reads. `ADD COLUMN` gains a field that `AlterTableCmd.Format` does not print. `ADD CONSTRAINT` gains a subcommand that `AlterTableCmd.Format` renders as nothing; HEAD already dropped that text, so `sqlc fmt` and `TestFormat` reject it by fingerprint just as before.
- **Compiler:** none. It keeps calling `Parse` for schema files and query files alike.

`sqlc parse` output also changes by the `constraints` list on `CREATE TABLE`, the `AddConstraint` subcommands, and `constraint` on `AddColumn`.

### 7. Tests
- **`TestCatalogIndexes`** (`internal/engine/postgresql/catalog_index_test.go`) is rewritten for the smaller struct, with one table-driven entry per "(catalog unit test)" scenario.
  - Each entry parses with `NewParser().Parse`, as the compiler parses schema files, and applies each statement with `NewCatalog().Update`, failing on any error. It reads the table with `GetTable` and compares `Name`, `Keys`, `Unique`, `Primary`, `Method` and `Partial` with `go-cmp`.
  - **Why a unit test:** with no new output or error for indexes, no sqlc command can show one. The test's header comment says so, as CLAUDE.md requires.
- **`ddl_create_index/postgresql/pgx/v5/`**, the one end-to-end case the user chose: a successful `generate` (spec "Index DDL in a schema and in a query file").
  - Its schema exercises every handled statement, `DROP INDEX` among them, and the skipped ones.
  - Its query.sql holds a named `SELECT`, a named `DROP INDEX` (`DropEmailIndex`), an unnamed `DROP INDEX IF EXISTS users_name_idx;`, and the three skipped statements, each under its own `-- name:`.
  - It commits `sqlc.json` (`"sql_package": "pgx/v5"`), `schema.sql`, `query.sql`, `go/db.go`, `go/models.go` and `go/query.sql.go`.
  - **Goldens:** the test-writer generates them with the branch binary (`go run ./cmd/sqlc generate` in the case directory), then generates the same directory with sqlc built at `4a6e057` and diffs the two. `db.go` and `models.go` must be identical. `query.sql.go` may differ only by the `dropEmailIndex` constant and the `DropEmailIndex` method; nothing appears for the unnamed `DROP INDEX` or the three skipped queries. The golden is no longer HEAD-built for that query, because HEAD generates no `DropEmailIndex`.
  - So the case proves that index DDL does not disturb generation, that a named `DROP INDEX` generates an `:exec` method, and that an unnamed one and the three skipped statements generate nothing.
  - It has no `exec.json`, so it runs in every context.
- **Is a second case needed for `sqlc fmt`?** One directory runs one command, so one case cannot check both `generate` and `fmt`.
  - `ParseFile` runs the same loop as `Parse`, so it also returns the `DropIndexStmt`.
  - So `sqlc fmt --diff` on the same query.sql is checked once by hand (task 6.4) against the reading in Decision 6: it exits without an error, keeps both `DROP INDEX` statements and every `-- name:` comment as written, and leaves the three skipped statements as written. The case stays at one, as the user chose (Decision 1, former Q15).
- The seven round-1 error cases are deleted.

### 8. How each `TestReplay` context handles the change
- **base**: runs the new case and every existing case, with no existing golden change (no committed case holds a `DROP INDEX`).
- **managed-db**: builds the same legacy catalog. The new case's schema is valid PostgreSQL, so it runs there too. The `DropEmailIndex` query is also prepared against the database; PostgreSQL parses a utility statement without looking up the index, as for the existing `TRUNCATE` cases, and the description has no columns or parameters, so the output equals base.
- **core** (`SQLC_TEST_CORE=1`): the core parses with `Parse`, as before, and its `switch` arms do not match `IndexStmt`, `DropIndexStmt`, the new `CreateTableStmt.Constraints`, `AlterTableCmd.Constraint` or the `AT_AddConstraint` subtype (`internal/core/schema.Apply` returns nil for an unknown statement). `parseQueryCore` gives the named `DROP INDEX` no columns or parameters. So the new case generates the same code as base, and every other result equals HEAD's.
- **`TestFormat`**: existing results unchanged. The new case's `DROP INDEX` statements are skipped as having no faithful rendering (Decision 6).

### 9. Round-1 code to delete, revert or trim
In the working tree, relative to HEAD `4a6e057`:
- **Delete:**
  - `internal/sql/ast/rename_index_stmt.go`, `rename_constraint_stmt.go` and `comment_on_index_stmt.go`.
  - `internal/sql/catalog/index_name.go`: `clipUTF8`, `makeObjectName`, `chooseRelationName`, `indexColumnNames`, `containsString`, `figureIndexColname` and `figureColname`.
  - The seven directories `internal/endtoend/testdata/ddl_create_index`, `ddl_create_index_name`, `ddl_create_table_constraint_index`, `ddl_alter_table_add_constraint_index`, `ddl_drop_index`, `ddl_alter_index_rename` and `ddl_index_unknown_objects`. `ddl_create_index` is then recreated as the new success case.
- **Keep:** `internal/sql/ast/drop_index_stmt.go`, as it is.
- **Revert to HEAD:**
  - `internal/sql/ast/index_stmt.go` (`IndexIncludingParams`, `NullsNotDistinct`)
  - `internal/sql/ast/constraint.go` (`Including`, `NullsNotDistinct`)
  - `internal/sql/sqlerr/errors.go` (`MultiplePrimaryKeys`, `IndexRequiredByConstraint`)
  - `internal/engine/postgresql/convert.go` (the four INCLUDE / NULLS NOT DISTINCT lines)
  - `docs/howto/ddl.md` (the "Indexes" section: indexes are internal and change nothing a user sees)
  - `internal/compiler/compile.go` (`schemaParser` and the `parseCatalogLegacy` change)
- **Trim to the `DropIndexStmt` case only:** `internal/sql/astutils/walk.go` and `rewrite.go`.
- **Trim the AST:**
  - `constr_type.go`: drop `ConstrTypeExclusion`.
  - `create_table_stmt.go`: drop `OfType`, and reword the `Constraints` comment to "PRIMARY KEY and UNIQUE only".
  - `alter_table_cmd.go`: drop `AT_DropConstraint` and its `String()` case, drop the plural `Constraints`, and reword `Constraint`'s comment to cover `AT_AddConstraint` and `AT_AddColumn`.
- **Trim `internal/engine/postgresql/parse.go`:**
  - drop the `RenameStmt` `OBJECT_INDEX` / `OBJECT_TABCONSTRAINT` arms, the `CommentStmt` `OBJECT_INDEX` arm, the `AT_DropConstraint` arm and the `OfTypename` block
  - make the `DropStmt` `OBJECT_INDEX` arm unconditional, and drop the `schema` flag of `translate` and the parse loop, and `ParseSchema`
  - in `AT_AddColumn`, set the singular `item.Constraint` to the first merged constraint instead of `item.Constraints`
  - narrow `isIndexConstraint` to PRIMARY / UNIQUE
  - replace `columnIndexConstraints` with the column merge of D4
- **Trim `internal/sql/catalog/index.go`:**
  - Keep, reduced to Decisions 2 and 5: the types, `newIndexKey` (with `singleColumn`), `indexMethod`, a simple `indexName`, `hasIndex`, `createIndex` (no column checks or errors), `addConstraintIndexes`, `dropIndex` (no ownership check or error), and `renameIndexColumn` / `dropIndexesReferencing` (key columns only). `getIndex` is deleted (Decision 5, accepted deviations).
  - Delete `relationNameUsed`, `present`, `joinNames`, `indexColumnName`, `checkIndexColumns`, `nameKeys`, `indexSchema` (unless `dropIndex` reuses it), `constraintIndex`, `constraintKind`, `newConstraintIndex`, `sameIndexShape`, `nodesEqual`, `valuesEqual`, `addIndexConstraints`, `isExclusion`, `dropConstraintIndex`, `renameIndex`, `renameConstraint`, `commentOnIndex`, `columnRefersTo`, `exprReferences`, `renameExprColumn` and `indexReferences`.
- **Trim `internal/sql/catalog/catalog.go`:** keep only the `IndexStmt` and `DropIndexStmt` cases.
- **Trim `internal/sql/catalog/table.go`:**
  - keep `Table.Indexes`, the `AT_AddConstraint` handling, the `AT_AddColumn` index handling (reading the singular `cmd.Constraint`), and the missing-table helper, narrowed to `AT_AddConstraint` and named `onlyAddConstraints`
  - drop `typed`, the pass reordering (subcommands apply in written order), `removeColumn` and the index rollback in `createTable` and `addColumn`
- **Rewrite:** `internal/engine/postgresql/catalog_index_test.go` (Decision 7).
- **Move:** `internal/endtoend/testdata/ddl_create_index/postgresql/stdlib/` to `ddl_create_index/postgresql/pgx/v5/` (Decision 1, driver).

## Deferred features (TODO)

Each item says what sqlc does meanwhile. Nothing regresses against HEAD. A deferred item only makes the catalog less precise than PostgreSQL.

**Fields** (the first lint needs none of them; each is one additive field later):
- the `Where` predicate as an AST node (only `Partial` for now), so a partial index can serve queries that imply its predicate
- `Include` (covering columns, `INCLUDE (...)`)
- `NullsNotDistinct`
- per-key properties in `IndexKey`: `Desc` / `NullsFirst` (normalized), `Collation`, `Opclass`, and the expression tree
- `Constraint` (the owning constraint's name), and `Deferrable` / `InitiallyDeferred`
- `Comment` (`COMMENT ON INDEX`)
- EXCLUDE constraints as indexes (GiST / SP-GiST), with their exclusion operators (`ExcludeOp`)
- physical properties: tablespace, `WITH (...)` storage parameters, `CONCURRENTLY`, operator-class parameters
- PostgreSQL 18+ `PRIMARY KEY / UNIQUE (..., r WITHOUT OVERLAPS)` builds a GiST index, but the catalog records `Method` `btree`, so a B-tree lint can count it as a match (Decision 1)

**DDL** (meanwhile the recorded index goes stale, or is missing):
- `ALTER INDEX ... RENAME` and `ALTER TABLE ... RENAME CONSTRAINT`: the old name stays recorded. The lint does not use names, but a later `DROP INDEX <new name>` then finds nothing, and the index stays recorded (stale).
- `ALTER TABLE ... DROP CONSTRAINT`: the constraint's index stays recorded (stale). The lint can then miss a query (a false negative).
- `ADD CONSTRAINT ... USING INDEX`: ignored. The existing index stays, without `Primary`.
- `COMMENT ON INDEX`: skipped.
- `ALTER INDEX ... SET SCHEMA`, `ALTER INDEX ... ATTACH PARTITION` and `REINDEX`: skipped or ignored.
- Column constraints that differ in deferrability (or `NULLS NOT DISTINCT`) merge; PostgreSQL keeps them apart, so sqlc lists one index fewer. For example `a int UNIQUE DEFERRABLE UNIQUE` or `a int PRIMARY KEY UNIQUE NULLS NOT DISTINCT`, in `CREATE TABLE` and `ADD COLUMN` (Decision 1). The "a = ? hits an index" lint is unaffected.
- Indexes PostgreSQL creates as side effects (`LIKE ... INCLUDING INDEXES`, partition clones, indexes made in functions or `DO` blocks): not recorded.
- `RENAME COLUMN` / `DROP COLUMN` inside expression keys: expression keys are opaque, so they are neither rewritten nor checked. An expression index on a dropped column stays recorded.
- `CREATE INDEX IF NOT EXISTS <name>` where `<name>` is a table or view: PostgreSQL skips it with a notice. sqlc records the index anyway, because `hasIndex` checks only index names. The result is a recorded index that does not exist, so the lint can miss a query (a false negative).
- `ALTER TABLE` pass order (PostgreSQL applies DROP CONSTRAINT first and ADD CONSTRAINT after column changes): sqlc applies subcommands in the order written.
- Two `ADD` subcommands of one `ALTER TABLE` keyed on the same column: PostgreSQL does not merge them either, but names the second with a number (`s1_a_key1`); sqlc reuses `s1_a_key`.
- A `Format` method for `DropIndexStmt`: `sqlc fmt` keeps the statement as written meanwhile.
- `ALTER TABLE ... ADD PRIMARY KEY` marking its columns NOT NULL: unchanged from HEAD (only a `CREATE TABLE` or column-level primary key does).

**DROP INDEX corner cases:**
- Dropping a constraint-backed index (`DROP INDEX t_pkey`): sqlc removes it. PostgreSQL rejects the statement ("cannot drop index ... because constraint ... requires it").
- Name resolution through `search_path`: an unqualified name is looked up only in the default schema (`public`).
- `DROP INDEX ... CASCADE` / `RESTRICT`: treated like a plain drop.

**Naming corner cases** (meanwhile names can differ from PostgreSQL's; only `DROP INDEX` reads them):
- 63-byte truncation (PostgreSQL's `makeObjectName`, which shortens the longer part), including UTF-8-safe clipping.
- A parenthesized key that PostgreSQL treats as a plain column, such as a qualified `((users.email))`, is recorded as an expression key, because `newIndexKey` accepts only a one-field `ColumnRef`. The lint can then flag a query the index does serve (a false positive).
- Numbering on collision (`t_a_idx1`, `t_pkey1`) against tables, views and other indexes. Until then, two unnamed indexes on the same columns share a name, and a later `DROP INDEX` of that name removes the first.
- INCLUDE columns in chosen names (`t_a_b_idx`), and numbering of repeated columns (`t_a_a1_idx`).
- `FigureColnameInternal` naming for expressions (`lower` → `t_lower_idx`, casts, `COLLATE`, subscripts, `CASE` / `COALESCE` / ...). Every expression is named `expr` for now.
- Table-level duplicates (`PRIMARY KEY (a), UNIQUE (a)`, or a column `UNIQUE` plus a table `UNIQUE (a)`): one index in PostgreSQL, two entries here. And primary key first: PostgreSQL creates the pkey index before the others; sqlc keeps written order.

**Errors** (meanwhile accepted silently, as at HEAD):
- `relation "<name>" already exists` for an index or constraint name in use
- `column "<c>" of relation "<t>" does not exist` for unknown key, INCLUDE or EXCLUDE columns, with the typed-table exception
- `multiple primary keys for table "<t>" are not allowed`
- `cannot drop index <i> because constraint <c> on table <t> requires it`
- statement-level atomicity: rolling back a failing `CREATE TABLE`, `ADD COLUMN` or multi-name `DROP INDEX`
- real statement positions in catalog errors (every catalog error prints `schema.sql:1:1:`)

**Accuracy reporting:** a way for the catalog to mark what it does not model (deferred constraints, `NULLS NOT DISTINCT`, `WITHOUT OVERLAPS`, table-level duplicates, ...), so a future `vet` lint can report that its result may be inaccurate (Decision 1, deferrability).

**Other engines:** MySQL, SQLite, DuckDB, ClickHouse, SQL Server and Spanner. Each would fill the same struct from its own converter. They are not in this fork.

**Analysis core:** indexes in the core's SQLite catalog (`sql_class` kind `'i'` and a `sql_index` table). This needs `catalogdb` regenerated with an sqlc that still has the `sqlite` engine. It is planned as a follow-up.

**Visibility:** exposing indexes to plugins, `vet` CEL or a command, and documenting them in `docs/howto/ddl.md`. Both come with the lint. The user plans to drop plugins altogether (Decision 1).

## Risks / Trade-offs

- [Stale or missing entries for deferred DDL] → Listed above with their effect on the lint.
- [Behaviour visible only to a unit test] → Accepted, and stated in the test's header. The end-to-end case guards that output does not change.
- [Chosen names differ from PostgreSQL's in corner cases, so `DROP INDEX <PostgreSQL's name>` misses] → This only happens for truncated, numbered or expression names, which are listed under the naming corner cases. A miss leaves a stale entry, never an error.
- [A named `DROP INDEX` in a query file now generates a method] → Chosen by the user (Decision 1), who expects few such queries. It matches what `DROP TABLE` does; no committed case or example holds one (Decision 6). Users who want no method leave the statement unnamed.
- [`sqlc fmt` changes for a query file holding `DROP INDEX`] → The statement is kept as written and the next statement is now formatted (Decision 6). Checked once by hand in task 6.4 (Decision 7). A later regression would not be caught automatically; the user accepted this.
- [Stripping round 1 leaves dead code] → Task 7.4 greps for the removed identifiers.

## Migration Plan

No existing golden to regenerate. A user whose query file holds a named `DROP INDEX` gets one new method on the next `sqlc generate`; leaving the statement unnamed avoids it. Rolling back means reverting the change.

## Open Questions

None. Questions 12–15 were answered by the user and are now in Decision 1, with the later `DROP INDEX` answer ("Parse it always") and the pgx/v5 driver choice.
