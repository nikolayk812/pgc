# Tasks

The user approved starting without committing first. The working tree also holds TODO comments in `internal/codegen/golang/postgresql_type.go` and `internal/compiler/analyze.go`; keep them. Each numbered group is one step. When its verification passes, stop and report that the step is ready for the user to review and commit; never commit. Start the next group when the user says so. Group 3 can run in parallel with 2.

Rules for every task: keep the diff small, and leave a borderline piece in place rather than rewrite it. The last section lists code that must not be touched. From group 2 on, a golden that changes means stop and report.

`TestReplay` and `TestExamples` need PostgreSQL. All paths of cases are under `internal/endtoend/testdata/`.

## 1. Move the tests to the database (owner: test-writer)

No code outside tests changes in this group. The opt-out still exists, but no test uses it afterwards.

- [x] 1.1 One run in `internal/endtoend/endtoend_test.go`.
  - Remove `withoutDatabase`, `textContext`, the `contexts` map and the outer loop. Keep the subtest name `base/<case>`: specs and agent instructions use it, and a `-run` that matches nothing would pass silently.
  - Move the server lookup into a helper that returns the URI. If there is no server, the test fails with a message that names `POSTGRESQL_SERVER_URI` and Docker. Add `managedDatabase(uri string) func(*config.Config)`, which sets `Servers` and `Database{Managed: true}` on every query set.
  - `Exec` in `case_test.go`: delete `Contexts`. `TestReplay` looks up the server once, before any case, and fails as a whole without one. The `fmt` and `parse` cases then do not run either.
  - `parseStderr` and `FindTests` lose the context argument; update `ddl_test.go` and `fmt_test.go`.
  - `TestExamples`, `BenchmarkExamples` and `BenchmarkReplay` use `managedDatabase`, and fail without a server.
  - Verify: with PostgreSQL, everything in 1.2 to 1.5 passes. Without it (Docker stopped, variable unset), `go test ./internal/endtoend -run TestReplay` fails once with that message, and runs no case.

- [x] 1.2 Mechanical edits. Remove `contexts` from all 76 `exec.json` files that have it; delete the 69 files that hold nothing else. In the 9 cases with a `stderr/` directory, delete `stderr/base.txt` and move `stderr/managed-db.txt` to `stderr.txt`: `insert_select_invalid`, `invalid_func_args`, `invalid_group_by_reference`, `invalid_params`, `invalid_queries_bar`, `invalid_table_alias`, `order_by_non_existing_column`, `relation_does_not_exist`, `strict_function_checks`. Verify: `grep -rn '"contexts"' internal/endtoend/testdata` and `find internal/endtoend/testdata -name base.txt` find nothing.

- [x] 1.3 The 29 cases that never ran with a database. Regenerate by running sqlc in the case directory with a temporary config that adds `servers` and `database.managed: true`; do not commit that config.

  Rows marked **measure** have no expected result yet: earlier results came from PostgreSQL 16 and from code that let PostgreSQL's types win everywhere, which was not kept. Before you regenerate anything, run `sqlc diff` for them on 18.7 and report all differences. If a type gets worse, for example a real type becomes `any`, stop until the user has decided. The losses listed in proposal.md are expected; only report them.

  | Case | What happens |
  |---|---|
  | `ddl_create_func_exists`, `ddl_create_table_invalid_inherits/postgresql/stdlib` | Pass unchanged; pgc rejects the schema before connecting |
  | `fmt/postgresql`, `parse_basic/postgresql` | Pass unchanged, without a database |
  | `interval/pgx/v5`, `join_left/postgresql`, `limit/pgx/v5`, `mix_param_types/postgresql`, `params_location/postgresql/pgx/v5`, `select_limit/postgresql/pgx/v5`, `select_union/postgres/pgx/v5` | Regenerate: `LIMIT` and `OFFSET` become `int64`. **Measure** whether anything else changes |
  | `func_return_date/postgresql/pgx/v5` | **Measure** |
  | `codegen_json` | Regenerate: exactly two parameter types change from `bigserial` to `bigint`, PostgreSQL's name. Every field stays, as the main spec requires |
  | `coalesce_as/postgresql/pgx/v5`, `func_aggregate/postgresql`, `order_by_binds/postgresql`, `null_if_type/postgresql/stdlib`, `pg_generate_series/postgresql/pgx/v5`, `pointer_type_import/postgresql/pgx/v5`, `valid_group_by_reference/postgresql`, `builtins/postgresql` | **Measure.** Types are expected to change |
  | `update_set_on_conflict/postgresql/pgx` | Regenerate `stderr.txt`: the same five errors in PostgreSQL's words |
  | `case_value_param/postgresql` | PostgreSQL rejects `CASE $1 WHEN true`. Use `CASE $1 WHEN 'hi' THEN 'Hello' WHEN 'bye' THEN 'Goodbye' ELSE value END`, then **measure** |
  | `params_placeholder_in_left_expr/postgresql` | PostgreSQL rejects `$1` as both `int` and `varchar`. Use `$1 = id AND $2 = name` in the second query, then **measure** |
  | `unknown_func/pgx/v5` | PostgreSQL rejects the missing function. Create it in `schema.sql` inside a `DO` block, which pgc's own catalog does not read: `DO $$ BEGIN CREATE FUNCTION frobnicate(text) RETURNS text LANGUAGE sql AS 'SELECT $1'; END $$;`. Then **measure**; the parameter must still be named `frobnicate` |
  | `pg_dump` | Change `CREATE SCHEMA public;` to `CREATE SCHEMA IF NOT EXISTS public;`, because a managed database already has it. Remove `meta.invalid_schema` if `TestValidSchema` then passes. A schema file with the plain statement is no longer tested. **Measure** the generated code |
  | `returning_old_new/postgresql/pgx/v5` | Needs PostgreSQL 18, which `require-database-analysis` sets up. Never checked, so **measure** |
  | `pg_vector/postgresql/pgx` | See 1.4 |
  | `ddl_create_table_unknown_type/postgresql/pgx` | Has never run, because its context `unknown` does not exist. Enable it and regenerate `stderr.txt` |

  Verify: `go test ./internal/endtoend -run 'TestReplay|TestValidSchema|TestFormat'` passes, and `cd internal/endtoend/testdata && go build ./...` passes.

- [x] 1.4 `pg_vector/postgresql/pgx`: neither the container nor CI has the extension. In `schema.sql`, replace `CREATE EXTENSION` with a stand-in, and use `embedding vector` without `(3)`:
  ```sql
  CREATE TYPE vector;
  CREATE FUNCTION vector_in(cstring) RETURNS vector LANGUAGE internal IMMUTABLE STRICT AS 'textin';
  CREATE FUNCTION vector_out(vector) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'textout';
  CREATE TYPE vector (INPUT = vector_in, OUTPUT = vector_out);
  CREATE FUNCTION vector_distance(vector, vector) RETURNS float8 LANGUAGE sql AS 'SELECT 1.0::float8';
  CREATE OPERATOR <-> (LEFTARG = vector, RIGHTARG = vector, FUNCTION = vector_distance);
  ```
  PostgreSQL accepts this and reports `vector` for the parameter. If pgc's catalog rejects one of the statements, put it in a `DO` block. Remove `meta.invalid_schema`. Verify: the case passes and `go/` still uses `pgvector.Vector`. Whether `go/` is otherwise unchanged must be **measured**, as in 1.3.

- [x] 1.5 Examples: remove `analyzer` from the configs of `authors`, `batch`, `booktest`, `jets` and `ondeck`. They would still load with it, but until 2.2 it would keep these tests off the database, and users copy the examples. Their generated code must be **measured** with `sqlc diff` first, as in 1.3; report any difference before regenerating. `TestExamplesVet` already creates a database for each. Verify: `go test --tags=examples ./internal/endtoend -run 'TestExamples'` passes, and `cd examples && go test --tags=examples ./...` passes.

## 2. Remove the in-memory mode

Review with whitespace ignored, because the main block of `parseQuery` moves one level left.

- [x] 2.1 (owner: developer) `internal/compiler/engine.go`: remove the `if` that reads `conf.Analyzer.Database`, so that `conf.Database == nil` always fails and the analyzer is always created. Leave the nil check in `Close`. Verify: `go build ./...`.

- [x] 2.2 (owner: developer) `internal/compiler/parse.go`, `parseQuery`: remove `if c.analyzer != nil` and its `else`. Verify: 2.6.

- [x] 2.3 (owner: developer) `internal/compiler/analyze.go`: delete `analyzeQuery`, the `failfast` parameter and its two branches, and the `validate.Slice` call (2.5). Merge `inferQuery` and `_analyzeQuery` into one `inferQuery`. Keep `check` and the error list as they are otherwise. Verify: `grep -rnE "failfast|Analyzer\.Database|analyzeQuery" internal --include='*.go'` finds nothing.

- [x] 2.4 (owner: developer) `internal/config/config.go`: add a one-line comment to `SQL.Analyzer` and `StrictFunctionChecks`: accepted for existing configs, no effect. Keep both fields and their keys in `v_two.json`. Print no warning. Docs are in 3.1.
  - The configs of `strict_function_checks/postgresql` and `sqlc_narg/postgresql/stdlib` keep the option, and their goldens do not change. They cover "A config with strict_function_checks still generates" and "An unknown function fails with PostgreSQL's error".
  - Verify by hand: with a `database`, `analyzer.database: false` and `true` both give `int64` for `LIMIT $1` ("The old opt-out next to a database is ignored"). `strict_function_checks/postgresql` gives the same error with `false` and without the option.

- [x] 2.5 (owner: developer) Delete `internal/sql/validate/slice.go`. Its check never fires: it looks for `ast.In`, but the parser returns `IN` as an `A_Expr`. Leave the rest of `sqlc.slice` as it is. Verify: `grep -rn "validate.Slice" internal --include='*.go'` finds nothing.

- [x] 2.6 (owner: developer) Verify: `go build ./...`, `go vet ./...` and `go test ./...` pass with PostgreSQL, and no golden changed.

## 3. Docs (owner: developer)

- [x] 3.1 `docs/reference/config.md`: say that `database` is always required, and drop the exception for `analyzer.database`. For `analyzer.database` and `strict_function_checks`, say that they are accepted but have no effect, because PostgreSQL checks every query. Leave `strict_order_by`. Verify: `grep -rn "in-memory" docs --include='*.md'` finds nothing outside `changelog.md`.

- [x] 3.2 `CLAUDE.md` and `internal/endtoend/CLAUDE.md`: `TestReplay` runs each case once, with a managed database, and fails without a server. Say that `go test ./...` needs PostgreSQL or Docker, and correct "Basic Unit Tests (No Database Required)". Verify by reading both against `endtoend_test.go`.
  - Test contexts are gone, and `"contexts"` in `exec.json` is now ignored without an error. Remove the rule that describes them in `openspec/config.yaml` (line 41).
  - `.claude/agents/reviewer.md` and `.claude/agents/test-writer.md` also mention contexts. By the user's decision, this change does not edit them.
  - Verify: `grep -nE '"contexts"|TestReplay. context|<context>|managed-db' openspec/config.yaml CLAUDE.md internal/endtoend/CLAUDE.md` finds nothing.

- [x] 3.3 `docs/reference/cli.md`, `docs/guides/development.md`, `docs/howto/vet.md` and the `rules` example in `docs/reference/config.md`: remove what still treats the database as optional. Verify: `grep -rnE "no-database|PG_HOST" docs --include='*.md'` finds nothing outside `changelog.md`.

## 4. Verification (owner: developer)

- [x] 4.1 `go build ./...`, `go vet ./...` and `go test --tags=examples -timeout 20m ./...` pass with PostgreSQL 18, and the verbose output shows no skipped case other than those limited by `os`.
- [x] 4.2 Without PostgreSQL and Docker, `go test ./...` fails with the message from 1.1, and no case is reported as skipped.
- [x] 4.3 By hand, in a scratch project outside the repository, because no case is added for these:
  - Without `database`, `generate`, `compile`, `diff` and `vet` exit 1, write no file and print the exact error from the spec ("No database configured").
  - The same config with `analyzer.database: false` prints the same error ("The old opt-out does not replace a database").
  - The connection error for a URI on a closed port ("The database is not running").
  - `relation "authors" does not exist` for an empty database.

## Not in this change

Do not touch this code. It is listed for the follow-ups in design.md.

Runs with a database, but its result is not used:

- `internal/sql/validate/insert_stmt.go` and `func_call.go`. `inferQuery` collects their errors, and `parseQuery` drops them. `func_call.go` is the only reader of `StrictFunctionChecks`.
- `check`, the error list and the `pre.ParamErr` check in `inferQuery`, and `errs` in `find_params.go`. `analysis.Named` is never read.
- Types that `resolve.go` gives to parameters, such as `integer` for `LIMIT`. PostgreSQL's type replaces them, unless it is `any`.
- The `*ast.BetweenExpr` branches in `resolve.go` and `find_params.go` never run: the parser returns `BETWEEN` as an `A_Expr`.

Looks unused, but decides generated code:

- The "does not exist" and "is ambiguous" errors in `resolve.go`: one of them removes the names of all parameters in the query.
- The `GROUP BY` and `ORDER BY` checks in `output_columns.go`: a failing check makes expressions nullable.
- The column types in `output_columns.go`. `combineAnalysis` overwrites only `DataType`, and codegen prefers `Type`, which is set for table and view columns, casts and `coalesce(column, ...)`. In a query with `sqlc.embed`, PostgreSQL's columns are usually dropped, so all types come from here. Views and `CREATE TABLE AS` in schema files need them for `models.go`.

Results of two experiments, run on the cases that already use a database. They ran on PostgreSQL 16 with an earlier way of merging the answers, so repeat them before relying on the lists:

- **Naming each parameter separately** changed `query.sql.go` in seven cases and nothing else: `cte_update`, `cte_update_multiple`, `cte_with_in/postgresql/pganalyze`, `insert_select_case`, `insert_select_param`, `select_subquery` and `select_subquery_alias`.
  - Side effects to settle first: `sqlc.narg` inside `IN (...)` is ignored for a `NOT NULL` column, and `sqlc.slice` becomes a Go slice that pgx cannot send to `IN ($1)`. Both already happen when every parameter is traced.
- **Removing the `GROUP BY` and `ORDER BY` checks** changed only `join_using`. It fixed outer-join columns that could not hold NULL.
  - It broke 11 kinds of expressions that return NULL, because pgc calls them never null. Among them: `max` and `sum`, `nullif`, `upper(x)`, arithmetic, casts and comparisons on nullable columns, scalar subqueries, `CASE` with NULL, and a count from a left-joined subquery.

What we learned from letting PostgreSQL's types and column names win. It worked and passed all tests, but was cut from `require-database-analysis` to keep that change small:

- **Type names.** `format_type` returns long names such as `bigint`, and names with a length or quotes, such as `numeric(10,2)` and `"UserRole"`, which codegen does not know. This query returns nearly the names pgc uses. It gave one row for each of the 705 types on PostgreSQL 16:
  ```sql
  SELECT
      CASE
          WHEN n.nspname = 'public' THEN ''
          WHEN n.nspname = 'pg_catalog' THEN
              CASE WHEN e.typname IN ('varchar', 'bpchar', 'bit', 'varbit', 'timestamp', 'timestamptz', 'time', 'timetz')
              THEN 'pg_catalog.' ELSE '' END
          WHEN e.typtype NOT IN ('c', 'e') AND pg_catalog.pg_type_is_visible(e.oid) THEN ''
          ELSE n.nspname || '.'
      END || e.typname || CASE WHEN e.oid <> t.oid THEN '[]' ELSE '' END
  FROM pg_catalog.pg_type t
  LEFT JOIN pg_catalog.pg_type a ON a.typarray = t.oid
  JOIN pg_catalog.pg_type e ON e.oid = coalesce(a.oid, t.oid)
  JOIN pg_catalog.pg_namespace n ON n.oid = e.typnamespace
  WHERE t.oid = $1;
  ```
- **Same type, other spelling.** `serial`, `serial4`, `bigserial`, `serial8`, `smallserial` and `serial2` are plain integers in PostgreSQL. If both names mean the same type, keep the one in the schema files. Otherwise a `db_type` override applies to a model but not to the query that returns it.
- **Which overrides match changes for database users**, for example those on `bigint`, `numeric` or `pg_catalog.timestamptz`. Matching with and without `pg_catalog.` alike would avoid most of it. But an override on `numeric` would then also apply to `sum(price)`, which can be NULL while pgc calls it not null.
- **Enums.** `format_type` leaves out the schema of an enum on the `search_path`, and codegen then looks in `public`. The query above adds it. If the schema files declare the enum without a schema, use the bare name. An enum with a dot in its name, and one in `public` named like a built-in type, such as `public.path`, need extra care.
- **Columns next to `sqlc.embed`.** Pair the columns before merging: an embed takes as many of PostgreSQL's columns as its table has.
- **Column names.** PostgreSQL's names change the goldens of `coalesce`, `select_text_array` and `unnest`: `Bar_2` becomes `Coalesce`. Ignore `?column?`. A `:one` query that returns only `ROW(1, 2)` then does not compile, because the result is named `row`.
