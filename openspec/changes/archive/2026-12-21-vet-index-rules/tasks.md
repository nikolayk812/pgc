# Tasks

Groups 1 to 4 are for `developer`, group 5 is for `test-writer`, and group 6 is the final check. Ticked tasks are done and stay as they are. The code groups and the tests can be done in parallel from the spec. Decisions are cited as "D<n>" from design.md.

Before starting: the larger version is saved in `../pgc-vet-index-rules-full.patch`. Do not change that file.

## 1. Catalog (`developer`)

- [x] 1.1 Views are marked (D14): `Table.View` in `internal/sql/catalog/table.go`, set in `createView` (`view.go`) and, for a materialized view, in `createTableAs`; the constant `ObjectTypeMatView` in `internal/sql/ast/object_type.go`. Verified by the existing `TestReplay/base` corpus.

## 2. Rule package `internal/vetrule` (`developer`)

- [x] 2.1 `registry.go`: keep `Query` and `Rule`. Remove the `rules` map and `register`. Make `All()` return a literal `[]Rule{{Name: "pgc/index/leading-column", Check: leadingColumn}}` (D7). Drop the sentence about `init` from the package comment. Verify with 2.2.
- [x] 2.2 `leading_column.go`: replace the rule with the v1 logic, using the functions in design.md, "Layers, in build order", and delete `blocks.go`, `equality.go` and `index.go`:
  - `singleTable`: for `*ast.SelectStmt`, `*ast.UpdateStmt` and `*ast.DeleteStmt`, count `FromClause`, `Relations` + `FromClause`, and `Relations` + `UsingClause`. Return nil when `WithClause` is set, when there is not exactly one item, or when the item is not an `*ast.RangeVar`
  - `lookupTable`: return nil for a schema that starts with `pg_` or is `information_schema`, a non-empty `Alias.Colnames`, a `GetTable` error, or `table.View`
  - `equalityColumns`: accept `ast.BoolExprTypeAnd` over accepted conditions, and an `*ast.A_Expr` with `Kind == ast.A_Expr_Kind_OP`, the single name `=`, a bare `*ast.ColumnRef` on one side and a value on the other. A value is an `*ast.ParamRef`, an `*ast.A_Const`, or an `*ast.TypeCast` of a value
  - `leadingColumn`: report nothing when any column is missing from the table or is the first key of an index that is not partial (D5, D6). Otherwise return one message per column. The table name is written as in the query

  Verify: `go build ./...` and `go vet ./internal/vetrule ./internal/cmd` pass, `wc -l internal/vetrule/*.go` shows two files and about 200 lines, and the cases of group 5 pass.

## 3. `vet` command (`developer`)

- [x] 3.1 `internal/cmd/vet.go` registers every `vetrule.All()` entry in `Vet` and runs `rule.Builtin` in `checkSQL`. It needs no edit for v1.
- [x] 3.2 Check by hand that built-in names stay reserved. In a copy of `internal/endtoend/testdata/vet_index_leading_column/` outside the repository, add a top-level `rules: [{name: pgc/index/leading-column, rule: "true"}]` to its `sqlc.yaml`, and run `sqlc vet` there. Verify: it exits 1 and prints `type-check error: a rule with the name 'pgc/index/leading-column' already exists`.

## 4. Docs (`developer`)

- [x] 4.1 `docs/howto/vet.md`, section `### pgc/index/leading-column`: keep the introduction, the YAML, the example and the disable example. Replace the paragraphs "Filters that count", "Indexes that count", "`AND` and `OR`" and "What is checked" with a short text that says:
  - it checks a SELECT, UPDATE or DELETE on one table, with only `column = value` conditions joined by `AND`; a value is a parameter or a literal, optionally cast
  - one column that is the first key of an index is enough; primary keys and unique constraints count, partial indexes do not
  - everything else is not checked: joins, sub-selects, `WITH`, `UNION`, `OR`, `IN`, `= ANY`, and a query with any other condition
  - views of any kind are skipped
  - indexes copied by `LIKE ... INCLUDING INDEXES` (or `INCLUDING ALL`) and those a partition gets from its parent are not seen, so disable the rule for queries that rely on them

  Change the sentence on naming: the table is written as in the query. Verify: the section says nothing the spec does not, and `git diff HEAD -- docs/howto/vet.md` touches only this section.

## 5. Tests (`test-writer`)

Engine for every case: PostgreSQL. Verify each case with `go test ./internal/endtoend -run 'TestReplay/base/<case>$'` and `go test ./internal/endtoend -run 'TestFormat/<case>$'`.

- [x] 5.1 `vet_index_leading_column/`: replace `schema.sql`, `query.sql` and `stderr.txt` with those of the scenarios "Leading keys and statement kinds", "Silent statements" and "Views and CREATE TABLE AS". `query.sql` holds the queries of the first scenario, then those of the second. `sqlc.yaml` and `exec.json` stay. Needs 2.2.
- [x] 5.2 Delete `vet_index_leading_column_boolean/`, `vet_index_leading_column_index_kinds/`, `vet_index_leading_column_nested/`, `vet_index_leading_column_operators/` and `vet_index_leading_column_skipped/`. Verify: `ls -d internal/endtoend/testdata/vet_index*` lists only the two cases of this group.
- [x] 5.3 `vet_index_leading_column_disable/`, scenario "Listed, disabled and unlisted". No edit for v1.

## 6. Verification

- [x] 6.1 `go build ./...`, `go vet ./...` and `go test ./...` pass.
- [x] 6.2 `go test ./internal/endtoend -run 'TestReplay/base'` and `go test ./internal/endtoend -run TestFormat` pass, and so does `SQLC_TEST_CORE=1 go test ./internal/endtoend -run 'TestReplay/core/vet_'`. With PostgreSQL running, `go test ./internal/endtoend -run 'TestReplay/managed-db/vet_'` passes too.
- [x] 6.3 `git status --porcelain internal/endtoend/testdata` lists only the two new case directories, and no existing golden is modified (`catalog-indexes`, "Existing cases are unchanged").
