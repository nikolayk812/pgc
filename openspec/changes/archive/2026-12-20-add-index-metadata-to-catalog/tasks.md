# Tasks

This list replaces the round-1 and round-2 task lists. The working tree holds the round-1 implementation, so groups 1–5 strip it back to design.md and adapt what stays. HEAD is commit `4a6e057`. Groups 1–5 are for `developer`; group 6 ("Tests") is for `test-writer` and can be written in parallel; group 7 is the integration check. Spec: `specs/catalog-indexes/spec.md`. Design decisions are cited as "D<n>"; the full removal list is D9. After the user's "Parse it always" answer (D1), the parse mode and the compiler change are undone by the new tasks 3.3 and 5.2, the end-to-end case moves to pgx/v5 in 6.4, and the unit test follows in 6.5; tasks 3.2, 5.1, 6.2 and 6.3 stay ticked as history.

## 1. Strip round 1

- [x] 1.1 Delete files and revert others to HEAD (D9):
  - delete `internal/sql/ast/rename_index_stmt.go`, `rename_constraint_stmt.go`, `comment_on_index_stmt.go` and `internal/sql/catalog/index_name.go`; keep `internal/sql/ast/drop_index_stmt.go` as it is
  - `git checkout 4a6e057 -- internal/sql/ast/index_stmt.go internal/sql/ast/constraint.go internal/sql/sqlerr/errors.go internal/engine/postgresql/convert.go docs/howto/ddl.md`

  The tree will not build until group 4 is done. Verify: `git diff 4a6e057 --stat -- internal/sql/ast/index_stmt.go internal/sql/ast/constraint.go internal/sql/sqlerr internal/engine/postgresql/convert.go docs` is empty.

## 2. AST (`internal/sql/ast`, `internal/sql/astutils`)

- [x] 2.1 Trim the round-1 AST to D3:
  - `constr_type.go`: keep `ConstrTypePrimary = 7` and `ConstrTypeUnique = 8`; delete `ConstrTypeExclusion`
  - `create_table_stmt.go`: delete `OfType`; keep `Constraints []*Constraint` (`json:"constraints,omitempty"`) with the doc comment "PRIMARY KEY and UNIQUE constraints, table-level and column-level, in the order written; a column-level one is keyed on its column"
  - `alter_table_cmd.go`: delete `AT_DropConstraint` and its `String()` case, and the plural `Constraints` field; keep `AT_AddConstraint` (after `AT_SetNotNull`) and its `"AddConstraint"` case; keep `Constraint *Constraint` with a comment saying it holds the constraint an `AT_AddConstraint` adds, or the merged PRIMARY KEY / UNIQUE of the column an `AT_AddColumn` adds (keyed on that column; merging is task 3.4), and is kept apart from `Def` because `Def` is typed `*ColumnDef`
  - `drop_index_stmt.go`: unchanged (`DropIndexStmt{IfExists bool; Indexes []*TableName}`, no `Format`)

  Do not touch any `Format` method. Verify: `git diff 4a6e057 --stat -- internal/sql/ast` shows only these four files, and `go build ./internal/sql/ast`.
- [x] 2.2 In `internal/sql/astutils/walk.go` and `rewrite.go`, keep only the round-1 `*ast.DropIndexStmt` case (walking `Indexes`; `a.applyList(n, "Indexes")` in `rewrite.go`) and remove every other round-1 case (`RenameIndexStmt`, `RenameConstraintStmt`, `CommentOnIndexStmt`, `AlterTableCmd.Constraint` / `Constraints`, `Constraint.Including`, `IndexStmt.IndexIncludingParams`). Verify: `git diff 4a6e057 -- internal/sql/astutils` shows only the two `DropIndexStmt` cases; `go build ./internal/sql/...`.

## 3. PostgreSQL converter (`internal/engine/postgresql/parse.go`)

- [x] 3.1 Trim `translate` to D4:
  - delete the `Node_RenameStmt` `ObjectType_OBJECT_INDEX` and `ObjectType_OBJECT_TABCONSTRAINT` arms and the `Node_CommentStmt` `ObjectType_OBJECT_INDEX` arm, so those statements reach HEAD's `errSkip` defaults again
  - delete the `AlterTableType_AT_DropConstraint` arm and the `OfTypename` block
  - in `AT_AddColumn`, replace `item.Constraints = columnIndexConstraints(...)` with `item.Constraint` set to the column's first `CONSTR_PRIMARY` / `CONSTR_UNIQUE` (`convertConstraint` with `Keys` = the column name), or nil (since task 3.4: the merged constraint)
  - narrow `isIndexConstraint` to `CONSTR_PRIMARY` / `CONSTR_UNIQUE`, and replace `columnIndexConstraints` with a simple loop (each `CONSTR_PRIMARY` / `CONSTR_UNIQUE` → `convertConstraint` with `Keys` = the column name; no deferrability folding)
  - keep, in the one `TableElts` pass, table-level and column-level constraints appended to `create.Constraints` in written order, and the `AT_AddConstraint` arm for PRIMARY / UNIQUE

  Verify: `echo 'ALTER INDEX i RENAME TO j; ALTER TABLE t RENAME CONSTRAINT a TO b; COMMENT ON INDEX i IS $$x$$; ALTER TABLE t DROP CONSTRAINT c;' | go run ./cmd/sqlc parse --dialect postgresql` prints the same as a sqlc built at `4a6e057`.
- [x] 3.2 (Superseded by 3.3.) Schema and query modes (D4, D6): give the parse loop and `translate` a `schema bool`, threaded through any recursive calls. `Parse` and `ParseFile` pass `false`; the new exported `func (p *Parser) ParseSchema(r io.Reader) ([]ast.Statement, error)` passes `true`. The `Node_DropStmt` `ObjectType_OBJECT_INDEX` arm builds `ast.DropIndexStmt` only when `schema` is true, and returns `errSkip` otherwise. Nothing else depends on the mode. Verify: `echo 'DROP INDEX i; DROP INDEX IF EXISTS s.a, b;' | go run ./cmd/sqlc parse --dialect postgresql` prints the same as the `4a6e057` binary (no statements); `go test ./internal/engine/postgresql/...` passes once task 6.3 is in.
- [x] 3.3 Remove the parse mode (D4, D6): delete `ParseSchema` and the `schema bool` parameter of `translate` and of the parse loop, including every recursive call that threads it. Make the `Node_DropStmt` `ObjectType_OBJECT_INDEX` arm build `ast.DropIndexStmt` (`IfExists: n.MissingOk`, each name via `parseRelation(obj).TableName()`) unconditionally, so `Parse` and `ParseFile` both return it. Leave the `RenameStmt` / `CommentStmt` index cases in their `errSkip` defaults. Verify: `echo 'DROP INDEX i; DROP INDEX IF EXISTS s.a, b;' | go run ./cmd/sqlc parse --dialect postgresql` prints two `DropIndexStmt` statements (the second with `IfExists` and two names); `echo 'ALTER INDEX i RENAME TO j; COMMENT ON INDEX i IS $$x$$;' | go run ./cmd/sqlc parse --dialect postgresql` prints the same as the `4a6e057` binary; `grep -rn 'ParseSchema' internal` finds nothing.
- [x] 3.4 Merge a column's key constraints (D1, D4): replace the simple per-column loop with `columnKeyConstraint(col, cons) *ast.Constraint`, merging all `CONSTR_PRIMARY` / `CONSTR_UNIQUE` into one whatever their deferrability (no grouping, no `DEFERRABLE` / `INITIALLY ...` attribute handling): `Contype` PRIMARY if any is, `Conname` from the PRIMARY KEY else the first, falling back to the first name written; `Keys` = the column. Use it in `Node_CreateStmt` (append it) and `AT_AddColumn` (`item.Constraint` = it). Table-level constraints are untouched. Verify: `go test ./internal/engine/postgresql -run TestCatalogIndexes` passes once task 6.6 is in.

## 4. Catalog (`internal/sql/catalog`)

- [x] 4.1 Reduce `index.go` to D2 and D5:
  - `Index{Name, Keys, Unique, Primary, Method, Partial}` and `IndexKey{Column}`
  - helpers `newIndexKey(*ast.IndexElem) IndexKey` (a lone single-field `ColumnRef` counts as a column), `indexMethod(*string) string` (lower case, `btree` by default), `indexName(table string, keys []IndexKey, label string) string` (`<table>_<cols>_<label>`, `expr` for an expression key) and `(*Schema).hasIndex(name string) bool`
  - `(*Catalog) createIndex(*ast.IndexStmt) error`: unknown schema or table → nil; name already in the schema → nil; else append with `Partial` true when `stmt.WhereClause` is present (not nil and not `*ast.TODO`)
  - `(*Table) addConstraintIndexes(cons []*ast.Constraint)`: PRIMARY KEY / UNIQUE without `Indexname` → append (name `Conname`, else `<table>_pkey` / `indexName(..., "key")`); no error path
  - `(*Catalog) dropIndex(*ast.DropIndexStmt) error`, reduced: each name resolves in its written schema or `c.DefaultSchema`; remove the index with that name from the table holding it, constraint-backed or not; skip unknown schemas and names; always return nil
  - `renameIndexColumn` and `dropIndexesReferencing` reduced to key columns
  - delete every other round-1 function listed in D9

  Verify: `go build ./internal/sql/catalog` and `go vet ./internal/sql/catalog`.
- [x] 4.2 Trim `catalog.go` and `table.go` to D5:
  - `Update`: keep only the `*ast.IndexStmt` → `createIndex` and `*ast.DropIndexStmt` → `dropIndex` cases
  - `createTable`: call `tbl.addConstraintIndexes(stmt.Constraints)` before the append; delete the rollback and the `typed` field
  - `alterTable`: apply subcommands in written order, as at HEAD (delete the pass reordering); `AT_AddConstraint` → `table.addConstraintIndexes([]*ast.Constraint{cmd.Constraint})`; `AT_AddColumn` → when the column was actually added (not skipped by `IF NOT EXISTS`) and `cmd.Constraint != nil`, the same call; keep `onlyConstraintCmds`, narrowed to `AT_AddConstraint`, so a missing table is ignored
  - `addColumn` reports whether it added the column; delete `removeColumn` and the index rollback
  - `renameColumn` calls `renameIndexColumn`; `dropColumn` calls `dropIndexesReferencing`

  Verify: `go build ./...` and `go vet ./...` pass; `git diff 4a6e057 --stat -- internal/core internal/cmd internal/sql/sqlerr` is empty.

## 5. Compiler (`internal/compiler`)

- [x] 5.1 (Superseded by 5.2.) In `internal/compiler/compile.go`, add the unexported interface `schemaParser { ParseSchema(io.Reader) ([]ast.Statement, error) }`, and in `parseCatalogLegacy` parse each schema file with `ParseSchema` when `c.parser` implements it, else with `Parse` (D6). Leave `parseCatalogCore`, `parseQueries` and the `Parser` interface unchanged. Verify: `git diff 4a6e057 -- internal/compiler` touches only `compile.go`, limited to `schemaParser` and `parseCatalogLegacy`; `go test ./internal/compiler/...` passes; `go test ./internal/endtoend -run 'TestReplay/base'` and `go test ./internal/endtoend -run TestFormat` match `4a6e057` except for the deleted round-1 cases.
- [x] 5.2 Revert the compiler (D1, D6): `git checkout 4a6e057 -- internal/compiler/compile.go`, which removes `schemaParser` and the `parseCatalogLegacy` change. Verify: `git diff 4a6e057 -- internal/compiler` is empty; `go build ./...` passes; `grep -rn 'schemaParser' internal` finds nothing.

## 6. Tests (`test-writer`)

- [x] 6.1 Delete the seven round-1 error-case directories under `internal/endtoend/testdata/`: `ddl_create_index`, `ddl_create_index_name`, `ddl_create_table_constraint_index`, `ddl_alter_table_add_constraint_index`, `ddl_drop_index`, `ddl_alter_index_rename` and `ddl_index_unknown_objects`. Verify: `git status --porcelain internal/endtoend/testdata` lists none of them.
- [x] 6.2 (Superseded by 6.4.) PostgreSQL case `internal/endtoend/testdata/ddl_create_index/postgresql/stdlib/`, a successful `generate` (spec "Index DDL in a schema and in a query file"). It holds:
  - `sqlc.json` (`version: "1"`, one package `path: "go"`, `engine: "postgresql"`, `name: "querytest"`, `schema: "schema.sql"`, `queries: "query.sql"`)
  - `schema.sql` and `query.sql` from the scenario
  - the generated `go/db.go`, `go/models.go` and `go/query.sql.go`
  - no `exec.json`

  Produce the goldens with sqlc built at `4a6e057` (`git worktree add <dir> 4a6e057`, `go build -o <bin> ./cmd/sqlc` there, run `<bin> generate` in the case directory), then confirm the branch regenerates them byte for byte. `query.sql.go` must declare `GetUser` and nothing for the four skipped queries, `DropEmailIndex` included. Also run `<bin> fmt --diff` and the branch's `sqlc fmt --diff` in the case directory and confirm identical output, recorded in the PR description (D7, Open Question 15). Verify: `go test ./internal/endtoend -run 'TestReplay/base/ddl_create_index'` and `go test ./internal/endtoend -run 'TestFormat/ddl_create_index'` pass.
- [x] 6.3 (Updated by 6.5.) Rewrite `internal/engine/postgresql/catalog_index_test.go` (`TestCatalogIndexes`) for D2 (D7):
  - one table-driven entry per spec scenario marked "(catalog unit test)": "Recorded fields of explicit indexes", "Chosen names", "Repeated name and unknown table", "Constraint indexes in CREATE TABLE", "Constraints added after the table", "Columns added with constraints", "Dropping indexes", "Drop, rename and move", "Renamed key column" and "Indexes on a dropped column"
  - parse with `NewParser().ParseSchema`, apply each statement with `NewCatalog().Update(stmt, nil)` failing on any error, read with `GetTable`, and compare `Name`, `Keys`, `Unique`, `Primary`, `Method` and `Partial` with `go-cmp`
  - header comment: "Indexes are internal to the catalog: no sqlc output and no error shows them (design.md Decision 1), so this test pins what the catalog records. The ddl_create_index end-to-end case pins that output is unchanged."

  Lands together with task 3.2. Verify: `go test ./internal/engine/postgresql -run TestCatalogIndexes -v` passes, with every entry run.
- [x] 6.4 Move and update the end-to-end case (spec "Index DDL in a schema and in a query file", D1 driver, D7). After tasks 3.3 and 5.2:
  - move `internal/endtoend/testdata/ddl_create_index/postgresql/stdlib/` to `internal/endtoend/testdata/ddl_create_index/postgresql/pgx/v5/`; no stdlib variant remains
  - in `sqlc.json`, add `"sql_package": "pgx/v5"` to the package, as in `ddl_alter_table_index/postgresql/pgx/v5/sqlc.json`
  - in `query.sql`, add an unnamed `DROP INDEX IF EXISTS users_name_idx;` (no `-- name:` comment) right after the `DropEmailIndex` query, so the file matches the scenario; `schema.sql` is unchanged
  - regenerate `go/db.go`, `go/models.go` and `go/query.sql.go` with the branch binary (`go run ./cmd/sqlc generate` in the case directory, from a checkout path or with `-f`)
  - build sqlc at `4a6e057` (`git worktree add <dir> 4a6e057`, `go build -o <bin> ./cmd/sqlc` there), run `<bin> generate` on a copy of the case directory, and `diff -r` its `go/` against the committed `go/`: `db.go` and `models.go` must be identical, and `query.sql.go` may differ only by the `dropEmailIndex` constant (`-- name: DropEmailIndex :exec` then `DROP INDEX users_email_idx`) and `func (q *Queries) DropEmailIndex(ctx context.Context) error`; nothing for the unnamed `DROP INDEX` or the three skipped queries
  - run the branch's `sqlc fmt --diff` in the case directory once by hand and confirm (D6): no error, both `DROP INDEX` statements and every `-- name:` comment kept as written, and the three skipped statements kept as written; record the output in the PR description

  Verify: `go test ./internal/endtoend -run 'TestReplay/base/ddl_create_index'` and `go test ./internal/endtoend -run 'TestFormat/ddl_create_index'` pass, and `ls internal/endtoend/testdata/ddl_create_index/postgresql` shows only `pgx`.
- [x] 6.5 Update `TestCatalogIndexes` in `internal/engine/postgresql/catalog_index_test.go` (D7), after task 3.3:
  - parse with `NewParser().Parse` instead of `ParseSchema`
  - keep the "Dropping indexes" entry, and add one entry for the new scenario "Skipped index DDL"
  - change the header comment's last sentence to "The ddl_create_index end-to-end case pins sqlc's generated output for index DDL."

  Verify: `go test ./internal/engine/postgresql -run TestCatalogIndexes -v` passes, with every entry run, eleven in all.
- [x] 6.6 Add a `TestCatalogIndexes` entry for the scenario "Key constraints written on one column" (D7); the other entries' expectations should not change. Verify: `go test ./internal/engine/postgresql -run TestCatalogIndexes -v` passes, thirteen entries in all: "Key constraints written on one column" is the 7th, in spec order, followed by the developer's extra "Column added with several key constraints" (kept). Neither entry has a deferrability case; drop `t6` from the latter.

## 7. Verification

- [x] 7.1 `go build ./...`, `go vet ./...` and `go test ./...` pass at the root, and `cd internal/endtoend/testdata && go build ./...` passes.
- [x] 7.2 `go test ./internal/endtoend -run 'TestReplay/base'` passes. `git status --porcelain internal/endtoend/testdata` lists only `ddl_create_index/` (holding only `postgresql/pgx/v5/`), with no existing golden modified (`codegen_json` and `process_plugin_sqlc_gen_json` included). This covers the scenario "Existing cases are unchanged".
- [x] 7.3 `go test ./internal/endtoend -run TestFormat` and `SQLC_TEST_CORE=1 go test ./internal/endtoend -run 'TestReplay/core'` give the same results as at `4a6e057`. With a database up, `go test ./internal/endtoend -run 'TestReplay/managed-db/ddl_create_index'` passes, and `SQLC_TEST_CORE=1 go test ./internal/endtoend -run 'TestReplay/core/ddl_create_index'` passes against the same goldens.
- [x] 7.4 Under `internal/core`, `internal/cmd`, `internal/sql/sqlerr`, `protos/`, `internal/codegen` and `docs/`, `git diff 4a6e057 --stat` is empty, `git diff 4a6e057 -- internal/compiler` is empty, and `git diff 4a6e057 -- internal/sql/astutils` shows only the two `DropIndexStmt` cases. `grep -rnE 'RenameIndexStmt|RenameConstraintStmt|CommentOnIndexStmt|ConstrTypeExclusion|IndexIncludingParams|NullsNotDistinct|AT_DropConstraint|OfType \*TypeName|\.OfType\b|MultiplePrimaryKeys|IndexRequiredByConstraint|makeObjectName|figureColname|ParseSchema|schemaParser' internal` finds nothing. `openspec validate add-index-metadata-to-catalog --strict` passes.
