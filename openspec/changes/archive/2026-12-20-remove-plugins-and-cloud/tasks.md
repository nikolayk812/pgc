# Tasks

Groups 1 to 12 are code, tooling and docs, in build order. Group 13 holds the end-to-end test changes. They can be built in parallel with groups 2 to 12, but they pass only once groups 2 to 9 are in. Group 14 is the final verification. The edit rule for every surviving file is design Decision 2: remove only what refers to deleted code, or the plugin and Cloud branches themselves. No renames, no moves. The user's answers to the open questions are design Decision 1: the root module is tidied so wazero leaves it, verify is deleted with push, managed-databases.md is trimmed and kept, the existing unknown-field error is used, the other MySQL/SQLite leftovers wait for a follow-up change, and the WASM-only cache helpers stay.

`go build ./...` at the root fails from task 2.2 until task 6.3, because `internal/bundler` and `internal/quickdb` read `config.Cloud`. Each task in between verifies with package-level builds.

## 1. Baseline

- [x] 1.1 Record a baseline on `main` and write the pass/skip/fail counts, with the names of failing cases, in a note under this task:
  - at the root: `go build ./...`, `go vet ./...` and `go test ./...`
  - `go test ./internal/endtoend -run 'TestReplay/base'`
  - `SQLC_TEST_CORE=1 go test ./internal/endtoend -run 'TestReplay/core'`
  - if a database is available (`POSTGRESQL_SERVER_URI` or Docker), `go test ./internal/endtoend -run 'TestReplay/managed-db'`
  - `go test ./internal/endtoend -run 'TestFormat|TestJsonSchema|TestValidSchema'`

  Also record whether `sqlc-gen-json`, `sqlc-gen-test` and `test-json-process-plugin` were on `PATH`, since the plugin cases skip without them. Verify that the note exists.

  Baseline note (2026-12-20, `main` at 7ccaced, test counts are `go test -json` leaf results incl. subtests):
  - `go build ./...`: ok. `go vet ./...`: ok. `go test ./...`: ok, 5139 pass / 114 skip / 0 fail.
  - `TestReplay/base`: ok, 683 pass / 53 skip / 0 fail.
  - `TestReplay/core` (`SQLC_TEST_CORE=1`): package FAIL, 412 pass / 107 skip / 217 fail, no panic (ran to the end). Failing case directories: coalesce comment_on comparisons composite_type create_materialized_view create_table_as create_table_like create_view cte_recursive datatype ddl_alter_materialized_views_set_schema ddl_alter_table_add_column_if_not_exists ddl_alter_table_index ddl_alter_table_set_schema ddl_alter_type_add_value ddl_alter_type_rename ddl_alter_type_rename_and_update_columns ddl_alter_type_rename_value ddl_alter_type_set_schema ddl_comment ddl_create_enum ddl_create_procedure ddl_create_table_inherits ddl_create_table_like ddl_create_table_partition ddl_drop_schema duplicate_go_names emit_pointers_for_null_enum_types emit_pointers_for_null_types enum enum_ordering func_args func_args_typecast func_call_cast func_out_param func_return_series having insert_cte insert_select insert_select_invalid invalid_func_args invalid_group_by_reference invalid_params invalid_queries_bar invalid_table_alias join_clauses_order join_full join_left_same_table join_left_table_alias join_right json_tags_null_enum lower lower_switched_order materialized_views omit_unused_structs order_by_non_existing_column output_models_path output_models_shared overrides overrides_config overrides_decimal_package overrides_go_struct_tags params_in_nested_func pg_advisory_xact_lock pg_extensions refreshmatview relation_does_not_exist rename schema_scoped_enum schema_scoped_list schema_table_column_ref select_column_cast select_exists select_nested_count select_not_exists select_text_array sql_syntax_calling_funcs sqlc_embed star_expansion_from_cte star_expansion_series strict_function_checks subquery_calculated_column table_function unnest unnest_with_ordinality update_cte update_set_multiple.
  - `TestReplay/managed-db` (local PostgreSQL detected: `postgres://postgres:mysecretpassword@localhost:5432/postgres`): ok, 677 pass / 59 skip / 0 fail.
  - `TestFormat|TestJsonSchema|TestValidSchema`: ok, 3532 pass / 2 skip / 0 fail.
  - `sqlc-gen-json`, `sqlc-gen-test` and `test-json-process-plugin` were all absent from `PATH`, so the 4 `process_plugin_*` cases skipped in base, core and managed-db. The 3 `wasm_plugin_*` cases passed in all three contexts (network available).

## 2. Config

- [x] 2.1 Remove the `plugins`, `options` and per-query-set `codegen` keys (spec code-generators, "Top-level plugins are rejected", "Per-query-set codegen entries are rejected", "Top-level plugin options are rejected"):
  - In `internal/config/config.go`, delete the `Config.Plugins` and `Config.Options` fields, `type Plugin`, `SQL.Codegen`, `type Codegen` with its TODO comment, `CombinedSettings.Codegen` with its TODO comment, and the seven `ErrPlugin*` variables (`ErrPluginBuiltin`, `ErrPluginNoName`, `ErrPluginExists`, `ErrPluginNotFound`, `ErrPluginNoType`, `ErrPluginBothTypes`, `ErrPluginProcessNoCmd`).
  - In `internal/config/v_two.go` (`v2ParseConfig`), delete the `builtins`/`plugins` block, including its TODO, and the `for _, cg := range conf.SQL[j].Codegen` loop.
  - In `internal/config/v_two.json`, delete `properties.plugins` and `properties.sql.items.properties.codegen`.
  - In `docs/reference/config.md`, delete the `codegen` bullet under `### sql`, the `### codegen` section and the `### plugins` section.

  Verify that `go build ./internal/config/` and `go vet ./internal/config/` succeed, that `python3 -m json.tool internal/config/v_two.json` parses, and that `grep -nE 'Plugins|type Plugin|type Codegen|Codegen +\[\]|Options +map|ErrPlugin' internal/config/*.go` finds nothing.
- [x] 2.2 Remove the `cloud` key and the auth token (spec cloud-independence, "The cloud config block is rejected", "SQLC_AUTH_TOKEN is ignored"):
  - In `internal/config/config.go`, delete `Config.Cloud`, `type Cloud`, `ErrManagedDatabaseNoProject` and `ErrManagedDatabaseNoAuthToken`, and the `config.addEnvVars()` call and its error check in `ParseConfig`.
  - Delete `internal/config/env.go`.
  - In `internal/config/v_one.go`, delete `V1GenerateSettings.Cloud` and `Cloud: c.Cloud` in `Translate`.
  - In `internal/config/v_one.json` and `internal/config/v_two.json`, delete `properties.cloud`.
  - In `docs/reference/config.md`, delete the two `cloud:` lines from the Version 2 example.

  Verify that `go build ./internal/config/` and `go vet ./internal/config/` succeed, that both schemas parse with `python3 -m json.tool`, and that `grep -rn 'Cloud\|SQLC_AUTH_TOKEN\|cloud' internal/config/` finds nothing.

## 3. Compiler

- [x] 3.1 In `internal/compiler/compile.go`, delete the `if errors.Is(err, rpc.ErrUnauthenticated) { return nil, merr }` block, its comment, and the `internal/rpc` import. Verify that `go build ./internal/compiler/` succeeds and that `git diff internal/compiler/compile.go` contains only `-` lines.

## 4. Go codegen type mappers

- [x] 4.1 Delete `internal/codegen/golang/{mysql_type.go,sqlite_type.go,clickhouse_type.go,duckdb_type.go,googlesql_type.go,mssql_type.go,type_expr.go}`. In `go_type.go`, reduce the switch in `goInnerType` to `case enginePostgreSQL:` and `default:`. Verify that `ls internal/codegen/golang/*_type.go` prints only `go_type.go` and `postgresql_type.go` (spec engine-support, "Only the PostgreSQL type mapper remains").
- [x] 4.2 In `internal/codegen/golang/driver.go`:
  - reduce the engine `const` block to `enginePostgreSQL`;
  - delete `usesDriverTypes` and `validateSQLPackage`;
  - make the body of `usesPqArrays(engine string, driver opts.SQLDriver)` `return !driver.IsPGX()`, keep its signature, and reword the end of its comment from "pgx and the other engines' drivers scan a slice directly" to "pgx scans a slice directly". Drop the `fmt` import if it goes unused.

  In `gen.go`, delete the `validateSQLPackage` call in `Generate`. In `imports.go`, delete `driverTypes`, `overrideHasQualifier`, and the `if usesDriverTypes(engine) { ... }` block in `buildImports` with its comment. Verify that `go build ./internal/codegen/...`, `go vet ./internal/codegen/...` and `go test ./internal/codegen/...` succeed (design Decision 6).

## 5. Commands

- [x] 5.1 Remove plugin dispatch from generation (design Decisions 4 and 5):
  - In `internal/cmd/generate.go`, delete `findPlugin`, the `for i := range sql.Codegen` loop in `generator.Pairs`, the `case sql.Plugin != nil:` arm in `codegen()`, and the imports of `internal/ext/process`, `internal/ext/wasm` and `internal/config/convert`.
  - In `internal/cmd/process.go`, delete `OutputPair.Plugin`, the `if sql.Plugin != nil { combo.Codegen = *sql.Plugin }` block, and the `case sql.Plugin != nil:` arm of the trace-name switch.
  - In `internal/cmd/shim.go`, set `Codegen: &plugin.Codegen{}` in `pluginSettings`, delete `pluginCodegen`, `pluginProcess` and `pluginWASM`, and drop the `convert` import.

  Verify that `go vet ./internal/cmd/` reports no error in these three files (other files fail until 5.2).
- [x] 5.2 Remove the Cloud commands and the plugin environment check (spec cloud-independence, "No sqlc Cloud commands"):
  - Delete `internal/cmd/push.go` and `internal/cmd/verify.go`.
  - In `internal/cmd/cmd.go`, delete the `pushCmd.Flags()` line in `init`, `rootCmd.AddCommand(verifyCmd)`, `rootCmd.AddCommand(pushCmd)`, `debugProcessPlugins`, `ErrPluginProcessDisabled`, the `Env.Validate` method, the `DryRun` field and its `ParseEnv` line, and the imports that go unused (expected: `errors` and `internal/sqlcdebug`).
  - Delete the `e.Validate(conf)` blocks and their now-unused `e := ...Env` declarations in `Generate` (`generate.go`), `Process` (`process.go`) and `Vet` (`vet.go`).
  - In `vet.go`, replace the `switch s.Engine` after `CreateDatabase` with `uri := resp.Uri` (keeping `return uri, cleanup, nil`) and drop the `internal/quickdb` import.
  - In `internal/cmd/options.go`, delete `Tags`, `Against` and their TODO comment.
  - In `docs/reference/cli.md`, delete the `push` and `verify` lines.

  Verify that `go build ./cmd/sqlc/ ./internal/cmd/` and `go vet ./internal/cmd/` succeed, and that `go run ./cmd/sqlc --help` lists neither `push` nor `verify`.

## 6. Deleted packages

- [x] 6.1 Delete `internal/ext/wasm/` and `internal/ext/process/`. Verify that `ls internal/ext` prints only `handler.go` (spec code-generators, "Only the in-process handler remains under internal/ext").
- [x] 6.2 Delete `internal/config/convert/` (with `convert_test.go`). Verify that `grep -rn 'config/convert"' --include='*.go' .` finds nothing.
- [x] 6.3 Delete `internal/bundler/`, `internal/quickdb/` (including `v1/`) and `internal/rpc/`. Verify that `grep -rn 'internal/\(bundler\|quickdb\|rpc\)"' --include='*.go' .` finds nothing, and that `go build ./...` and `go vet ./...` at the root succeed (spec cloud-independence, "Cloud packages are gone").

## 7. Supporting packages

- [x] 7.1 In `internal/shfmt/shfmt.go`, delete the `if k == "SQLC_AUTH_TOKEN" { continue }` block in `NewReplacer` (design Decision 8). Verify that `go test ./internal/shfmt/` passes.
- [x] 7.2 In `internal/sqlcdebug/sqlcdebug.go`, delete the `processplugins` row of `Settings`. In `sqlcdebug_test.go` (`TestSettingValue`), rewrite the "Unset key returns its registered default" block to assert that `New("dumpcatalog").Value() == ""` and `New("dumpcatalog").IsSet() == false`, and leave `TestParse` unchanged. In `docs/reference/environment-variables.md`, delete the `### processplugins` section. Verify that `go test ./internal/sqlcdebug/` passes and that `grep -rn processplugins internal/ docs/` matches only the `TestParse` input string.

## 8. End-to-end harness

- [x] 8.1 In `internal/endtoend/case_test.go`, delete `Exec.Process`. In `internal/endtoend/endtoend_test.go` (`TestReplay`), delete the `if args.Process != "" { ... osexec.LookPath ... }` block and the `osexec` import. Verify that `go vet ./internal/endtoend/` succeeds.

## 9. Examples

- [x] 9.1 Delete the top-level `cloud:` block (`project: "01HAQMMECEYQYKFJN8MP16QC41"`) from `examples/authors/sqlc.yaml`, `examples/booktest/sqlc.json`, `examples/jets/sqlc.json`, `examples/batch/sqlc.json` and `examples/ondeck/sqlc.json`. Verify that `go test ./internal/endtoend -run 'TestExamples$|TestJsonSchema'` passes, that `git status --porcelain examples` shows only these five files, and, with a database available, that `go test --tags=examples ./internal/endtoend -run TestExamplesVet` passes.

## 10. Tooling and CI

- [x] 10.1 Delete `scripts/test-json-process-plugin/` and `scripts/mirror-go-plugin/`. In `Makefile`, delete the `test-json-process-plugin` and `remote-proto` targets, and keep `sqlc-gen-json`. Verify that `make -n sqlc-gen-json` still prints its `go build` line, and that `grep -n 'test-json-process-plugin\|remote-proto' Makefile` finds nothing.
- [x] 10.2 In `.github/workflows/ci.yml` (`test` job), delete the `install sqlc-gen-test` and `install test-json-process-plugin` steps, and the `CI_SQLC_PROJECT_ID`, `CI_SQLC_AUTH_TOKEN` and `SQLC_AUTH_TOKEN` env entries. Delete `.github/workflows/ci-kotlin.yml`, `ci-python.yml` and `ci-typescript.yml`. Verify that `ci.yml` still parses as YAML (`python3 -c 'import yaml,sys; yaml.safe_load(open(sys.argv[1]))' .github/workflows/ci.yml`), and that `grep -rn 'SQLC_AUTH\|SQLC_PROJECT\|sqlc-gen-test\|process-plugin' .github/` finds nothing.
- [x] 10.3 In `NOTICE`, delete the wazero block: its `====` header lines around `github.com/tetratelabs/wazero`, the module path line, and the `wazero` / `Copyright 2020-2023 wazero authors` attribution, together with the blank line that follows it. Once `go mod tidy` (12.1) has dropped wazero, the module is no longer distributed, so the attribution is false. Leave the intro paragraph and the `google.golang.org/grpc` block unchanged. Verify that `grep -n wazero NOTICE` finds nothing, and that the file still starts with the intro paragraph followed directly by the `google.golang.org/grpc` block.

## 11. Documentation

- [x] 11.1 Delete `docs/guides/plugins.md`, `docs/guides/privacy.md`, `docs/guides/migrating-off-hosted-managed-databases.md`, `docs/guides/migrating-to-sqlc-gen-kotlin.md`, `docs/guides/migrating-to-sqlc-gen-python.md`, `docs/howto/push.md`, `docs/howto/verify.md` and `docs/reference/language-support.md`. In `docs/toc.yaml`:
  - delete their entries;
  - move `howto/managed-databases.md` to the end of "How-to Guides" and delete the "sqlc Cloud" section;
  - set `unlisted: []`.

  Verify that every remaining page is listed once, by running `go test ./internal/docs/` after 11.2 and 11.3.
- [x] 11.2 Trim the pages that mention removed features:
  - `docs/reference/config.md`: delete the `#### kotlin` and `#### python` sections.
  - `docs/reference/environment-variables.md`: delete `## SQLCTMPDIR`, and drop the WASM plugin and WASM compilation examples from the `## SQLCCACHE` bullets (keeping "query analysis results" and "analyzing a query against a schema"), and the wazero example from the `exec/` bullet.
  - `docs/howto/ci-cd.md`: make the intro "two subcommands … `diff` and `vet`"; delete the `sqlc verify` and `sqlc push` paragraphs and the `### push` and `### verify` sections; make "General setup" read "Create two steps in your pipeline for `sqlc diff` and `sqlc vet`."
  - `docs/howto/generate.md`, `docs/howto/vet.md` and `docs/howto/managed-databases.md`: replace "hosted ephemeral database(s)" with "ephemeral database(s) on the configured server", and delete the `cloud:` lines from the `vet.md` example.
  - `docs/tutorials/getting-started-postgresql.md`: delete the "other language plugins are available" clause and the sentence about pushing to sqlc Cloud from the intro, and delete the `## Query verification` section.
  - `docs/guides/development.md`: delete the "Install `sqlc-gen-json` to avoid test failure" instruction and its code block.

  Verify that `git grep -n -i 'sqlc cloud\|dashboard.sqlc.dev\|SQLC_AUTH_TOKEN\|wasm\|language-support\|hosted ephemeral\|sqlc push\|sqlc verify' -- docs ':!docs/reference/changelog.md'` finds nothing.
- [x] 11.3 In `docs/reference/changelog.md`, turn the three links to deleted pages into plain text: `[pushing](../howto/push.md)`, `[verifying](../howto/verify.md)` and `[sqlc plugin](../guides/plugins.md)`. Leave the history text unchanged. Verify that `go test ./internal/docs/` passes.
- [x] 11.4 In `CLAUDE.md`, change the comment `# Build JSON plugin (required for some tests)` to `# Build the standalone JSON generator`. Verify that `grep -n -i 'plugin\|cloud\|push\|verify' CLAUDE.md` finds no reference to a removed feature.
- [x] 11.5 In `docs/howto/vet.md`, the `sqlc/db-prepare` example under "Alternatively, configure managed databases" sets `database.managed: true` with no `servers:` entry. Copied as is, `sqlc vet` fails in `internal/dbmanager` with `no PostgreSQL database server found`. Add the same `servers:` block that `docs/howto/managed-databases.md` uses, between `version: 2` and `sql:`:
  ```yaml
  servers:
  - engine: postgresql
    uri: "postgres://localhost:5432/postgres?sslmode=disable"
  ```
  Verify that the example now has a `servers:` entry for `engine: postgresql`, and that `go test ./internal/docs/` passes.
- [x] 11.6 In `docs/howto/managed-databases.md`, change the intro's "to power query analysis, linting and verification" to "to power query analysis and linting", since `sqlc verify` is removed. Change nothing else in the sentence. Verify that `grep -n -i verif docs/howto/managed-databases.md` finds nothing, and that `go test ./internal/docs/` passes.

## 12. Dependencies

- [x] 12.1 At the root, run `go mod tidy` (design Decision 7). Verify these:
  - `go build ./...` and `go vet ./...` succeed;
  - `grep -n 'tetratelabs/wazero\|riza-io/grpc-go' go.mod go.sum` finds nothing (spec code-generators "The WASM runtime is no longer a dependency", cloud-independence "The Cloud credentials module is no longer a dependency");
  - `ncruces/go-sqlite3` is still required at `v0.38.2`;
  - `git diff go.mod go.sum` only removes lines. Report any other change before committing it;
  - the nested modules' `go.mod`/`go.sum` are untouched.

## 13. Tests

End-to-end case changes to existing directories only. The user decided on 2026-12-20: "don't add new testcases for errors!" So no case, `stderr.txt` or `*_test.go` is added for the removed config keys; task 14.5 checks those errors by hand (design Decision 1).

- [x] 13.1 Delete the 7 plugin case directories under `internal/endtoend/testdata/`: `process_plugin_disabled`, `process_plugin_format_json`, `process_plugin_sqlc_gen_json`, `process_plugin_sqlc_gen_test`, `wasm_plugin_sqlc_gen_greeter`, `wasm_plugin_sqlc_gen_test` and `wasm_plugin_sqlc_gen_unsafe_paths` (spec code-generators, "No plugin cases remain"). Verify that `ls internal/endtoend/testdata | grep -E '^(process|wasm)_plugin_'` prints nothing, and that `go build ./...` in `internal/endtoend/testdata/` succeeds.
- [x] 13.2 Delete the `cloud:` block from the configs of 5 PostgreSQL cases, and change nothing else in them:
  - `internal/endtoend/testdata/invalid_insert_unknown_column/postgresql/pgx/sqlc.json`
  - `coalesce_as/postgresql/pganalyze/sqlc.json`
  - `nested_select/postgresql/pgx/sqlc.yaml`
  - `insert_select_case/postgresql/pgx/sqlc.yaml`
  - `cte_recursive_subquery/postgresql/pgx/sqlc.yaml`

  Verify that `go test ./internal/endtoend -run 'TestReplay/base/(invalid_insert_unknown_column|coalesce_as|nested_select|insert_select_case|cte_recursive_subquery)/'` passes as in the 1.1 baseline, and the same with `managed-db` when a database is available. Verify that no golden in those directories changed, and that `grep -rlE '"cloud"|^cloud:' internal/endtoend/testdata` finds nothing.

## 14. Verification

- [x] 14.1 At the root, run `go build ./...`, `go vet ./...`, `go vet --tags=examples ./...` and `go test ./...`, and `go build ./cmd/sqlc-gen-json/`. Verify that all succeed with no failures beyond the 1.1 baseline (spec engine-support "Existing builds and tests pass", code-generators "The standalone JSON generator still builds").
- [x] 14.2 Run `go test ./internal/endtoend -run 'TestReplay/base'` and `go test ./internal/endtoend -run 'TestFormat|TestJsonSchema|TestValidSchema'`. Verify these:
  - both pass;
  - compared with 1.1, the case count drops by exactly the 7 deleted cases. In pass/skip terms that is 3 fewer passes and 4 fewer skips: in the baseline the 3 `wasm_plugin_*` cases passed (network available) and the 4 `process_plugin_*` cases skipped (their binaries were not on `PATH`);
  - `git status --porcelain internal/endtoend/testdata` shows only the 7 deletions and the 5 config edits from 13.2, with no added file and no modified golden. That includes `codegen_json/gen/codegen.json` (spec code-generators "Go generation is unchanged", "JSON generation is unchanged").
- [x] 14.3 Run `SQLC_TEST_CORE=1 go test ./internal/endtoend -run 'TestReplay/core'`, and with a database, `go test -count=1 ./internal/endtoend -run 'TestReplay/managed-db'`. Pass `-count=1` on every managed-db rerun, because `go test` caches a result that came from a transient Docker pull failure. Verify that every failing case already failed in the 1.1 baseline, and that the totals differ from 1.1 only by the deleted cases (3 passes and 4 skips fewer) (spec cloud-independence "Managed-database replay is unchanged").
- [x] 14.4 Run `go build ./...` in `examples/`, `internal/goldeneye/` and `internal/endtoend/testdata/`. Verify that all succeed, and that `git diff --stat` shows no change to any nested `go.mod`/`go.sum`.
- [x] 14.5 One-off manual checks with the built binary, nothing committed. The Cloud-command, token and createdb scenarios cannot be reached through `TestReplay`: its harness dispatches only `generate`, `diff`, `vet`, `parse`, `analyze` and `fmt`, and passes no environment besides `SQLCEXPERIMENT`/`SQLCDEBUG`. The removed-config-key scenarios could be, but the user decided not to add cases for errors (design Decision 1). In a scratch directory outside the repository, holding a valid PostgreSQL `sqlc.yaml` with `gen.go`:
  - `sqlc push`, `sqlc upload` and `sqlc verify --against main` each exit 1 with the exact stderr from spec cloud-independence "No sqlc Cloud commands";
  - `sqlc --help` lists neither `push` nor `verify`;
  - `SQLC_AUTH_TOKEN=invalid sqlc generate` exits 0 (spec "A malformed token no longer fails generation");
  - with a local PostgreSQL in `servers:` and `database.managed: true`, `sqlc createdb` prints a `sqlc_createdb_…` URI on that server (spec "createdb still prints a local database URI");
  - `sqlc generate` on each of the five `sqlc.yaml` files from the removed-key scenarios, each next to a `query.sql` holding `-- name: Test :exec` / `SELECT 1;`, exits non-zero, writes nothing, and prints exactly the stderr the scenario gives (spec code-generators "A plugins block fails to parse", "A codegen entry fails to parse", "An options block fails to parse"; cloud-independence "A cloud block in a version 2 config fails to parse", "A cloud block in a version 1 config fails to parse").

  Delete the directory afterwards. Verify by writing the observed outputs in a note under this task.

  Observed (2026-12-20, binary built from the working tree, run in a scratch directory outside the repository, since deleted):
  - `sqlc push`: exit 1, stderr `Error: unknown command "push" for "sqlc"` / `Run 'sqlc --help' for usage.`
  - `sqlc upload`: exit 1, stderr `Error: unknown command "upload" for "sqlc"` / `Run 'sqlc --help' for usage.`
  - `sqlc verify --against main`: exit 1, stderr `Error: unknown command "verify" for "sqlc"` / `Run 'sqlc --help' for usage.`
  - `sqlc --help`: the command list is analyze, compile, completion, createdb, diff, fmt, generate, help, init, parse, version, vet. Neither `push` nor `verify` appears.
  - `SQLC_AUTH_TOKEN=invalid sqlc generate`: exit 0, no output, wrote `db/db.go`, `db/models.go`, `db/query.sql.go`.
  - `sqlc createdb` with `servers: [{engine: postgresql, uri: postgres://postgres:mysecretpassword@localhost:5432/postgres?sslmode=disable}]` and `database.managed: true`: exit 0, printed `postgres://postgres:mysecretpassword@localhost:5432/sqlc_createdb_1797769511357094000_cbbe0eff6a36e521?sslmode=disable`. That database was dropped afterwards.
  - `sqlc generate` on the five removed-key configs: each exited 1, wrote nothing (the directory held only `sqlc.yaml` and `query.sql` afterwards), and printed `error parsing sqlc.yaml: yaml: unmarshal errors:` followed by, in order: `  line 2: field plugins not found in type config.Config`, `  line 6: field codegen not found in type config.SQL`, `  line 2: field options not found in type config.Config`, `  line 2: field cloud not found in type config.Config` (v2), and `  line 2: field cloud not found in type config.V1GenerateSettings` (v1). All five match their scenarios exactly.
- [x] 14.6 Check the cleanup is complete:
  - `ls internal/ext` prints only `handler.go`;
  - `internal/bundler`, `internal/quickdb`, `internal/rpc` and `internal/config/convert` are gone;
  - `git grep -n 'grpc.sqlc.dev\|dashboard.sqlc.dev\|SQLC_AUTH_TOKEN' -- ':!openspec' ':!docs/reference/changelog.md'` finds nothing (spec cloud-independence "No Cloud endpoints remain").

  Review `git diff --stat` against design Decision 2. Every hunk in a surviving Go file only removes lines, with these added lines allowed:
  - `vet.go`'s `uri := resp.Uri`;
  - `shim.go`'s `&plugin.Codegen{}`;
  - the `sqlcdebug_test.go` rewrite;
  - the rewritten `usesPqArrays` comment in `driver.go` ("pgx scans a slice directly"). Its body `return !driver.IsPGX()` already existed, so it adds no line;
  - the gofmt re-alignment of the remaining fields: the 5 remaining field lines of `Config` in `internal/config/config.go`, and `Gen config.SQLGen` in `OutputPair` in `internal/cmd/process.go`.

  Outside Go files, the doc edits of group 11 rewrite and add lines; that includes the `servers:` block 11.5 adds to `docs/howto/vet.md` and the sentence 11.6 rewrites in `docs/howto/managed-databases.md`. `NOTICE` (10.3) only loses the wazero block.

  `internal/endtoend/fmt_test.go` and `ddl_test.go` are not modified. Verify too that no file under `internal/plugin/`, `protos/`, `internal/codegen/json/`, `cmd/sqlc-gen-json/` or `internal/ext/handler.go` is modified.

## Workflow follow-up

- Plan the separate follow-up change the user asked for, which removes the remaining MySQL/SQLite code (design Non-Goals).
- Note which database-backed suites could not run locally.
- After review, commit and archive the change, so that `code-generators` and `cloud-independence` move into `openspec/specs/` and the `engine-support` delta is applied.
