# Tasks

Rules for every task: only delete, plus the small edits named here. Do not move, rename or restructure code, and do not commit. No golden may change; if one does, stop and report.

A trial run in a copy of the repository made exactly these edits: 10 files, 45 lines added, 669 deleted. All tests passed with PostgreSQL 18.7, and no golden changed.

Line numbers refer to commit `f1f6636`. Tests need PostgreSQL 18. Cases are under `internal/endtoend/testdata/`.

## 1. Delete the code (owner: developer)

Tasks 1.1 to 1.4 only build together, so build after 1.4.

- [x] 1.1 `internal/compiler/resolve.go`, `resolveCatalogRefs`. Verify: 1.5.
  - Delete `case *ast.BetweenExpr:` (line 267), `case *ast.ParamRef:` (520) and `case *ast.In:` (523) of the outer `switch`. The parser returns `BETWEEN` and `IN` as `*ast.A_Expr`, and nothing sets a `ParamRef` as a parent. Keep the inner `case *ast.ParamRef:` under `*ast.FuncCall`.
  - Delete every `DataType`, `Unsigned`, `IsArray` and `ArrayDims` line from the `Column` literals. `combineAnalysis` overwrites them, or drops the whole list. Keep `Name`, `OriginalName`, `NotNull`, `Length`, `Table` and `IsNamedParam`: names, `column` overrides and the JSON output use them.
  - In `case *ast.A_Expr:`, delete the local `dataType` with its `||` check and TODO.
  - In `case *ast.FuncCall:`, delete `paramType` and everything that sets or checks it, including the `panic`. What remains:
    ```go
    paramName := argName
    if paramName == "" && i < len(fun.Args) {
        paramName = fun.Args[i].Name
    }
    if paramName == "" {
        paramName = funcName
    }
    ```
  - For an unknown function, build `&catalog.Argument{}` without a type, and the `catalog.Function` without `ReturnType`. Keep one argument per item: with `Args` nil the parameter would become nullable.
  - In `case *ast.TypeCast:`, change nothing except the error return. `toColumn` sets `Type`, which keeps the type name from the query.
  - Return only `[]Parameter`. Each `return nil, err` becomes `return nil`, and the four `sqlerr.Error` literals go. `found == 0` and `found > 1` can become one `if found != 1`. A failure must still return nil, not a partial list: that is what makes all parameters nullable.
  - `indexTable` always returns nil, so drop its result and the two checks.

- [x] 1.2 `internal/compiler/find_params.go`. Verify: 1.5.
  - Delete `case *ast.BetweenExpr:`, `case *ast.DeleteStmt:` and `case *ast.In:`, and the `LimitCount` block under `*ast.UpdateStmt`. PostgreSQL has no `LIMIT` in `DELETE` or `UPDATE`.
  - Delete `paramSearch.errs`. `findParameters` returns only `[]paramRef`. Keep the two `return p` statements after the `len(n.Cols.Items) <= i` checks: an `INSERT` without a column list reaches them (`insert_values_only/postgresql/pgx`).
  - Delete the field `paramRef.name`, which is never set, and its two uses in `resolve.go`. Delete `paramSearch.rangeVar` with `case *ast.RangeVar:`, because its value never reaches a parameter. Keep `paramRef.rv`.

- [x] 1.3 `internal/compiler/analyze.go` and `parse.go`. Verify: 1.5.
  - `inferQuery`: delete `errors`, `check`, `rerr`, `dollar`, the `pre.ParamErr` check and the calls of `validate.InsertStmt` and `validate.FuncCall`. `check` always returned nil, so the function went on after every error. Keep that for `buildQueryCatalog` and `outputColumns`, which can fail for valid queries: ignore their errors with `_`, and say why in a comment. Only `expand` and `source.Mutate` still return an error.
  - Move the `ParseTableName` call for `INSERT` to `parseQuery`, after PostgreSQL has accepted the query, and return its error there. Use the result for `InsertIntoTable`, and delete the field `analysis.Table`.
  - Sort `refs` by number only.
  - Delete the field `analysis.Named`.
  - `combineAnalysis`: in the loop over parameters, delete `if params[i].Column.DataType != "any"` and its comment, and keep the body. PostgreSQL's name for that type is `"any"` with quotes, so the check was always true. Keep the TODO about array dimensions. Leave the same check in the loop over columns for the second change.
  - `uniqueParamRefs` in `parse.go`: drop the parameter `dollar`, the `if !dollar` block and the check for number 0.

- [x] 1.4 Delete what nothing uses any more. Verify: 1.5.
  - The files `internal/sql/validate/insert_stmt.go` and `func_call.go`.
  - The files `internal/sql/ast/in.go` and `between_expr.go`, and their two cases in `internal/sql/astutils/walk.go`.
  - The field `Compiler.combo` in `internal/compiler/engine.go`. `NewCompiler` keeps its parameter.
  - Leave the option `strict_function_checks` in `internal/config`, which existing configs may use. Leave `Dollar` and `ParamErr` in `internal/sql/preprocess`, because that package's tests read them.

- [x] 1.5 Verify group 1: `go build ./...` and `go vet ./...` pass, `gofmt -l internal/compiler internal/sql` prints nothing, and `grep -rnE 'ast\.(In|BetweenExpr)\b|validate\.(InsertStmt|FuncCall)' internal --include='*.go'` finds nothing.

## 2. Tests (owner: test-writer)

By the user's decision, no case is added or changed. Existing cases cover the spec. Can run in parallel with group 1, except 2.2.

- [x] 2.1 Confirm that these cases hold what the spec quotes, and change nothing. Verify: `go test ./internal/endtoend -run 'TestReplay/base/(enum|limit|unknown_func|cte_update)/'` passes.

  | Case | Scenarios |
  |---|---|
  | `enum/postgresql/pgx/v5` | "A parameter follows its column", "A comparison follows its column" |
  | `limit/pgx/v5` | "LIMIT is not null" |
  | `unknown_func/pgx/v5` | "A function the schema files do not declare" |
  | `cte_update/postgresql/pgx` | "One parameter cannot be traced" |

- [x] 2.2 After group 1, check "A named argument of such a function" by hand, in a scratch project outside the repository with `database.managed: true`. Verify: `sqlc generate` exits 0 and writes `func (q *Queries) N(ctx context.Context, a string) (pgtype.Text, error)`. Before the change it panics with `named argument a has no type`.
  ```sql
  -- schema.sql
  DO $$ BEGIN CREATE FUNCTION hidden(a text) RETURNS text LANGUAGE sql AS 'SELECT $1'; END $$;
  -- query.sql
  -- name: N :one
  SELECT hidden(a => $1);
  ```

## 3. Verification (owner: developer)

- [x] 3.1 `go build ./...`, `go vet ./...` and `go test --tags=examples -timeout 20m ./...` pass with PostgreSQL 18.
- [x] 3.2 `go test ./internal/endtoend -run 'TestReplay/base/(enum|limit|unknown_func|cte_update|sqlc_narg|insert_values_only|sql_syntax_calling_funcs|codegen_json)'` passes.
- [x] 3.3 `git status --short internal/endtoend/testdata examples` prints nothing.

## Investigation results

For reference. Nothing here is a task.

### Where parameter nullability comes from

PostgreSQL's protocol reports only a type for each parameter.

| Source | Result |
|---|---|
| `sqlc.narg` | nullable, always wins |
| `INSERT` value, `UPDATE ... SET`, `ON CONFLICT ... SET` | the column's `NOT NULL` |
| Comparison or arithmetic (`A_Expr`, also `BETWEEN`, `IN`, `LIKE`) | `NOT NULL` of the first column on the left side, otherwise on the right |
| Cast, function argument, `LIMIT`, `OFFSET` | not null |
| No column found, such as `HAVING count(*) > $1` or `'%' \|\| $1` | nullable |
| One parameter cannot be traced | all nullable, without names |

- In the test cases, 335 queries have 494 parameters: 351 not null, 118 nullable, and 25 in 12 queries where one parameter cannot be traced.
- A parameter wrongly called not null does not fail at run time. The caller just cannot pass NULL, for example in `coalesce($1, nn)` or `$1::text IS NULL`. `sqlc.narg` solves it.

### What the deleted lines were

| Kind | Lines, about |
|---|---|
| Never runs: `BETWEEN` and `IN` in the search, and their syntax tree types | 275 |
| Repeats PostgreSQL's checks: the two `validate` files | 190 |
| Works out types in `resolve.go` | 35 |
| Collects or builds errors that are dropped, and choices for other engines | 170 |

### Overrides on `timestamptz`

Measured on a column declared `timestamptz`, before and after this change, with the same result:

| Override on | Column, model, cast, `coalesce` | Parameter without a cast, `max(ts)`, `now()` |
|---|---|---|
| `timestamptz` only | `time.Time` | `pgtype.Timestamptz` |
| `timestamptz` and `pg_catalog.timestamptz` | `time.Time` | `time.Time` |

If overrides matched both spellings, `max(ts)` would become `time.Time` with either setting, and that fails on NULL. Repair the nullability of aggregates first.

### For the follow-up on result columns

Nullability, checked against rows that hold NULL. "Never null" in bold is wrong.

| Result column | PostgreSQL (`attnotnull`) | pgc |
|---|---|---|
| Table column, `RETURNING`, through a subquery or `WITH` | right | right |
| `NOT NULL` column on the optional side of a `LEFT`, `RIGHT` or `FULL JOIN` of tables | **never null** | nullable |
| The same through a joined `WITH` query | **never null** | nullable |
| The same through a joined subquery or `LATERAL`, and `a LEFT JOIN (b JOIN c)` | **never null** | **never null** |
| `count(*)` from a joined subquery | nullable | **never null** |
| Outer join inside `UPDATE ... FROM`, `ROLLUP` | **never null** | **never null** |
| Outer join, and pgc's analysis fails, for example on `ORDER BY nn` with two columns `nn` | **never null** | **never null** |
| `RETURNING old.x` in `INSERT`, `new.x` in `DELETE` | **never null** | nullable |
| View column | always nullable | follows the source column |
| View over `max`, `sum` | nullable | **never null** |
| `count`, `EXISTS`, constants, `now()`, `row_number()` | nullable, not needed | never null, right |
| `max`, `min`, `sum`, `avg`, `array_agg`, `string_agg`, `bool_and`, `json_agg`, `lag` | nullable | **never null** |
| `upper(n)`, `nullif`, user functions that return NULL | nullable | **never null** |
| `coalesce` with a constant or a `NOT NULL` column | nullable, not needed | never null, right |
| `coalesce(n, NULL)`, `coalesce(a.n, b.nn)` with `b` outer joined | nullable | **never null** |
| `coalesce(sum(i), 0)`, `n IS NULL` | nullable, not needed | nullable, not needed |
| `CASE` with a constant in `ELSE` and a nullable `THEN` | nullable | **never null** |
| Cast of a nullable value, such as `n::text`, `max(i)::bigint` | nullable | **never null** |
| `ni + 1`, `ni > 1` on a nullable column | nullable | **never null** |
| Scalar subquery that finds no row | nullable | **never null** |
| `UNION` whose second part is nullable | nullable | **never null** |
| `sqlc.embed(b)` with `b` outer joined | not applicable | a model that cannot hold NULL, as in sqlc |

Test cases whose goldens change if only one rule of pgc is repaired:

| Repair | Cases |
|---|---|
| Outer join and a failed analysis: PostgreSQL's columns become nullable | 0 |
| `CASE` and `coalesce` | 0 |
| Scalar subqueries | 0 |
| Columns of an outer-joined subquery | 1 (`coalesce_join`) |
| Casts | 3 (`pg_timezone_names`, `star_expansion_series`, `unnest_with_ordinality`) |
| `UNION` | 4 (`cte_recursive*`) |
| Arithmetic and comparisons | 4 (`func_return_series`, two in `null_if_type`, `subquery_calculated_column`) |
| Aggregates and window functions | 5 (two in `func_aggregate`, `func_match_types`, two in `valid_group_by_reference`) |
| All together | 17 |

Some people write `max(ts)::timestamptz` to get a type without NULL, so the repair of casts needs the user's decision.

Types, over 1,121 result columns of the test cases:

- pgc's type wins for 935 of them. PostgreSQL uses the same name for 624 and another spelling of the same type for 309. The last two differ only by a length, such as `numeric(13,4)`.
- PostgreSQL's type everywhere changes 4 test cases. Without lengths (`format_type(oid, -1)`) it changes 3: `codegen_json`, `overrides_decimal_package` and `bit_string`.
- PostgreSQL's type only for columns that do not come straight from a table changes none.
- Columns next to `sqlc.embed` keep pgc's type, which can be wrong: `a.i + 1.5` becomes an integer. To use PostgreSQL's types there, skip as many of its columns as the embedded table has.

What the first step for columns can delete, with no golden changed, as 216 lines in a trial on top of this change:

- `selector.go` and its test.
- SQLite and MySQL branches in `expand.go`, `output_columns.go` and `returning.go`.
- `ParseRelationString` in `compat.go`.
- The second parse of the expanded query in `parseQuery`, because PostgreSQL has already checked that text.
- The `"any"` check for columns in `combineAnalysis`.
- In `output_columns.go`: the checks of `WindowClause`, `SelectStmt` as a target, and `BoolExprTypeIsNull`.

What must stay until the catalog comes from PostgreSQL: `outputColumns`, `sourceTables`, `outputColumnRefs`, `isTableRequired`, `returning.go` and `buildQueryCatalog`. Views and `CREATE TABLE AS` in schema files use them for `models.go`, and star expansion uses them inside `WITH` and subqueries.
