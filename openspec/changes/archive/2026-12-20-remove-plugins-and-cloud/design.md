# Design

## Context

See proposal.md for why. The current state, traced through imports and call sites:

- **External generators.** `codegen()` in `internal/cmd/generate.go` picks a handler. `sql.Gen.Go` goes to `ext.HandleFunc(golang.Generate)`, `sql.Gen.JSON` goes to `ext.HandleFunc(genjson.Generate)`, and a `sql.Plugin` (a `config.Codegen` entry from a query set's `codegen:` list) goes to `process.Runner` or `wasm.Runner`, looked up by name in the top-level `plugins:` (`config.Plugin`). The top-level `options:` (`Config.Options`, keyed by plugin name) is read only in that plugin branch. `internal/config/convert` (`YAMLtoJSON`) is imported only by that branch and by `pluginCodegen` in `internal/cmd/shim.go`. `internal/ext/wasm` is the only importer of `github.com/tetratelabs/wazero`, and the only caller of `cache.ExecDir`, `ActionCache.GetTree`/`PutTree` and `cache.SHA256Digest`.
- **The plugin protocol stays.** Every built-in generator receives a `plugin.GenerateRequest`. `pluginSettings` always fills `Settings.Codegen`, and for the built-in generators every field in it is empty. `gen: json` serializes the request with `protojson` and `EmitUnpopulated`, so `internal/endtoend/testdata/codegen_json/gen/codegen.json` commits `"codegen": {"out": "", "plugin": "", "options": "", "env": [], "process": null, "wasm": null}`.
- **sqlc Cloud.** `sqlc push` (`internal/cmd/push.go`) bundles each query set's `GenerateRequest` with `internal/bundler`, and uploads it through `internal/quickdb` (a gRPC client for `grpc.sqlc.dev`, which authenticates with `riza-io/grpc-go` basic credentials built from `cloud.project` and `SQLC_AUTH_TOKEN`). `sqlc verify` (`internal/cmd/verify.go`) downloads previously pushed query sets from the same service (`GetQuerySets`) and prepares them against a database from `internal/dbmanager`. `internal/rpc` maps the service's `Unauthenticated` status to `rpc.ErrUnauthenticated`, which `internal/compiler/compile.go` also checks. `internal/config/env.go` reads and validates `SQLC_AUTH_TOKEN` into `Cloud.AuthToken`. `config.ErrManagedDatabaseNoProject` and `config.ErrManagedDatabaseNoAuthToken` are declared but never returned. `quickdb.MySQLReformatURI` is called from the MySQL arm in `internal/cmd/vet.go`, which is dead now that MySQL is gone.
- **What is not Cloud.** Managed databases (`database.managed: true`) are created by `internal/dbmanager` on the config's `servers:` list. `sqlc createdb`, `sqlc vet` and the `TestReplay` `managed-db` context use the same path, and none of it touches `quickdb`. `internal/sqltest` starts local PostgreSQL only.
- **Config decoding.** v1 and v2 configs are decoded with `yaml.v3` and `KnownFields(true)`, so a key without a struct field fails as `yaml: unmarshal errors:` / `line N: field <key> not found in type <type>`, which `readConfig` prints after `error parsing <file>: `. No committed case pins a config parse error today. `TestFormat` and `TestValidSchema` call `config.ParseConfig` on every case and `t.Fatal` on an error.
- **Dead engine mappers.** `goInnerType` in `internal/codegen/golang/go_type.go` switches on `req.Settings.Engine` to `mysqlType`, `postgresType`, `sqliteType`, `clickhouseType`, `duckdbType`, `googlesqlType` and `mssqlType`. Only `postgresql` reaches it now. The helpers in `type_expr.go` (`columnType`, `typeExprName`, `typeExprArg`, `typeExprLastArg`, `nullableGoType`) are used only by the ClickHouse, DuckDB, GoogleSQL and SQL Server mappers. `postgresql_type.go` has a local variable named `columnType` but does not call the function. In `driver.go`, `usesDriverTypes` is true only for those four engines. It drives `validateSQLPackage` (called from `Generate` in `gen.go`), the early return in `usesPqArrays`, and the `driverTypes` imports block in `imports.go` (with its helper `overrideHasQualifier`). For `postgresql` all of these are no-ops.

## Goals / Non-Goals

**Goals:**
- Delete every file and directory whose only purpose is an external generator, sqlc Cloud or a removed engine's Go type mapping.
- Edit surviving files only to remove what refers to deleted code, or the plugin and Cloud branches themselves (Decision 2).
- Keep every Go and JSON golden byte for byte the same.
- Add no end-to-end case, `stderr.txt` golden or `*_test.go` for the new config errors (user decision, Decision 1).

**Non-Goals:**
- Changing `internal/plugin`, `protos/plugin`, `internal/ext/handler.go`, `internal/codegen/json` or `cmd/sqlc-gen-json`.
- Removing helpers in surviving files whose only caller is deleted, when they do not refer to deleted code: `cmd.Process` in `process.go` (only `push` called it), and the WASM-only functions in `internal/cache`. Both stay (user decision, Decision 1).
- Touching the MySQL/SQLite leftovers outside the Go type mappers: the MySQL `sql_driver` (`github.com/go-sql-driver/mysql`) with its `copyfrom` template, the `config.Engine*` constants for removed engines, the JSON schema `engine` enums, the MySQL arms in `createdb.go`, `dbmanager` and the `managed-db` mutator, and `vet.go`'s `go-sql-driver/mysql` import. The user chose to remove them in a separate follow-up change (Decision 1).

## Decisions

### 1. Settled by the user (not reopened)
- Only Go code generation, "and probably JSON". No other languages through WASM. "Code structure must stay the same just unused files and dir can be deleted."
- In scope: (1) plugins and WASM: `internal/ext/wasm`, `internal/ext/process`, the plugin branch of `codegen()`, the `plugins:` and per-package `plugin:` config (`config.Plugin`, `ErrPlugin*`, the JSON schemas), `scripts/test-json-process-plugin`, `scripts/mirror-go-plugin`, the `test-json-process-plugin` Makefile target, the 7 `wasm_plugin_*`/`process_plugin_*` cases, and the plugin and language docs. (2) The dead engine type mappers in `internal/codegen/golang`, the `go_type.go` switch, and the engine constants and cases in `driver.go`. (3) `sqlc push` and `internal/bundler`. The user added "also I need to delete sqlc Cloud support!", which covers everything tied to the hosted service.
- Keep: built-in `gen: go` and `gen: json`, `internal/codegen/json`, `cmd/sqlc-gen-json`, `internal/plugin`, `protos/plugin` and `internal/ext/handler.go`.
- The user answered the open questions of the first draft of this plan (2026-12-20):
  - **wazero: "Tidy, drop wazero".** The brief first kept `github.com/tetratelabs/wazero` because the analysis core was thought to run on it. The investigation showed that `ncruces/go-sqlite3 v0.38.2` uses `go-sqlite3-wasm/v6` (built with `wasm2go`), and that `internal/ext/wasm` is wazero's only importer. The root module is tidied, so wazero and every other module that becomes unused leave `go.mod`/`go.sum` (Decision 7).
  - **verify: "Delete with push".** `sqlc verify` only checks against query sets pushed to sqlc Cloud, so it goes with `push` (Decision 5).
  - **managed-databases.md: keep and trim.** Remove the hosted wording and move the page from "sqlc Cloud" to "How-to Guides" (Decision 12).
  - **Removed config keys: "Generic YAML error".** The existing yaml.v3 unknown-field error, with no new message (Decision 3).
  - **Other dead MySQL/SQLite code: "Separate follow-up".** Out of scope here (Non-Goals).
  - **No new error test cases** (user, 2026-12-20): "don't add new testcases for errors!" The removed config keys still fail with the generic yaml.v3 error (Decision 3), but no end-to-end case, `stderr.txt` golden or `*_test.go` pins it. Their spec scenarios follow from the strict decoding that `v1ParseConfig` and `v2ParseConfig` already do (`KnownFields(true)`): deleting a struct field is enough to produce the error. They are checked by hand in task 14.5. This supersedes the five `removed_config_keys/*` cases and the `TestFormat`/`TestValidSchema` skip in Decision 9 of the earlier draft.
  - **WASM-only helpers in shared files** (`cache.ExecDir`, `ActionCache.GetTree`/`PutTree`, `cache.SHA256Digest`, the WASM wording in `internal/cache` comments, `cmd.Process`): leave them, since they are functions in surviving files (Non-Goals).
- Keep managed databases against local or user-supplied servers, the `managed-db` replay context, `internal/sqltest`, and the vet features that work without the Cloud.

### 2. The edit rule for surviving files
Delete whole files and directories wherever the whole file is dead. In a surviving file, remove only:
- imports of deleted packages, and the code that uses them;
- the branches, fields, flags and errors that exist only for plugins or the Cloud;
- the code that only the deleted engine mappers reached (Decision 6).

No renames, no moves, no new abstractions. Function signatures stay the same where callers would otherwise have to change. Alternative considered: also simplify what becomes trivially dead, such as `Env` once `DryRun` goes, or `cmd.Process`. That was rejected as refactoring beyond what the user asked for.

### 3. Removed config keys fail through the existing unknown-field error
`Config.Cloud`, `Config.Plugins`, `Config.Options`, `SQL.Codegen` and `V1GenerateSettings.Cloud` are deleted with their types (`Cloud`, `Plugin`, `Codegen`). Because both decoders use `KnownFields(true)`, a config that still has one of these keys fails with the error `yaml.v3` already produces, for example:

```
error parsing sqlc.yaml: yaml: unmarshal errors:
  line 2: field plugins not found in type config.Config
```

No new code or message is added. The alternatives were a dedicated message (keep the fields, then reject them in `v2ParseConfig` with something like "plugins are not supported by pgc"), or keeping the fields and ignoring them. Ignoring them would turn a `codegen:` entry into a silent no-op. The user chose the generic error (Decision 1).

`CombinedSettings.Codegen` and its TODO comment go too. So do the seven `ErrPlugin*` errors, `ErrManagedDatabaseNoProject` and `ErrManagedDatabaseNoAuthToken`.

### 4. The JSON output keeps an empty `settings.codegen`
`pluginSettings` in `shim.go` sets `Codegen: &plugin.Codegen{}` in place of `pluginCodegen(cs, cs.Codegen)`, and `pluginCodegen`, `pluginProcess` and `pluginWASM` are deleted. Today, for built-in generators, `Options` is `[]byte{}` (from `convert.YAMLtoJSON` of a zero `yaml.Node`) and every other field is zero. With `protojson`'s `EmitUnpopulated`, an empty and a nil `bytes` field both print as `""`, and nil `env`, `process` and `wasm` print as `[]`, `null` and `null`. So the output is identical. Leaving `Codegen` nil was rejected: it would print `"codegen": null` and change the committed JSON golden for every `gen: json` user. With its last callers gone, `internal/config/convert` (including `convert_test.go`) is deleted.

### 5. Commands
`internal/cmd/push.go` and `internal/cmd/verify.go` are deleted (verify with push, user decision). In `cmd.go`:
- drop the `pushCmd` flag line in `init`, and `rootCmd.AddCommand(verifyCmd)` and `rootCmd.AddCommand(pushCmd)`;
- drop `debugProcessPlugins` and `ErrPluginProcessDisabled`;
- drop the `Env.Validate` method, together with its three call sites in `generate.go` (`Generate`), `process.go` (`Process`) and `vet.go` (`Vet`). Each of those functions declares `e := o.Env` (or `opts.Env`) only for that call, so the declaration goes too;
- drop the `DryRun` field of `Env` and its line in `ParseEnv`, since only `push` read it.

In `options.go`, drop `Tags`, `Against` and their TODO comment.

In `process.go`, drop `OutputPair.Plugin`, the `combo.Codegen = *sql.Plugin` block and the `case sql.Plugin != nil:` arm of the trace-name switch.

In `generate.go`, drop `findPlugin`, the `sql.Codegen` loop in `Pairs`, and the `case sql.Plugin != nil:` arm of `codegen()`, with the `process`, `wasm` and `convert` imports.

In `vet.go`, the engine switch after `CreateDatabase` becomes `uri := resp.Uri`, and the `quickdb` import goes. Its only other arm was the dead MySQL one.

In `internal/compiler/compile.go`, drop the `rpc.ErrUnauthenticated` early return and the `internal/rpc` import. Only the hosted analyzer produced that error.

`createdb` stays unchanged.

### 6. Go codegen: delete the mappers and what only they reached
- Delete `mysql_type.go`, `sqlite_type.go`, `clickhouse_type.go`, `duckdb_type.go`, `googlesql_type.go`, `mssql_type.go` and `type_expr.go`.
- `go_type.go`: `goInnerType`'s switch keeps `case enginePostgreSQL:` and `default:`.
- `driver.go`: the engine `const` block keeps only `enginePostgreSQL`. `usesDriverTypes` and `validateSQLPackage` are deleted. `usesPqArrays` keeps its signature `(engine string, driver opts.SQLDriver)`, so its callers in `imports.go` and `query.go` stay untouched, and its body becomes `return !driver.IsPGX()`. Its doc comment ends "pgx scans a slice directly" in place of "pgx and the other engines' drivers scan a slice directly".
- `gen.go`: drop the `validateSQLPackage` call in `Generate`.
- `imports.go`: drop `driverTypes`, `overrideHasQualifier` and the `if usesDriverTypes(engine) { ... }` block in `buildImports`, together with its comment. `buildImports` keeps its `engine` parameter.

For `postgresql`, each removed branch was already a no-op, so generated code is unchanged. The MySQL `sql_driver`, its `go-sql-driver-mysql/copyfromCopy.tmpl` template and their checks in `gen.go`, `imports.go` and `template.tmpl` are a user-selectable option, not a type mapper. They stay, for the separate follow-up change the user chose (Non-Goals).

### 7. Dependencies
Run `go mod tidy` in the root module once every package is deleted (user decision, Decision 1). `github.com/tetratelabs/wazero` is imported only by `internal/ext/wasm`, and `github.com/riza-io/grpc-go` only by `internal/quickdb`, so both leave `go.mod` and `go.sum`. So may other modules that only these two pulled in, such as `riza-io`'s old `github.com/golang/protobuf` entry in `go.sum`. `ncruces/go-sqlite3` and its `go-sqlite3-wasm/v6` stay; they do not need wazero. The tidy is expected to only remove lines. Any other change, such as a version bump, means the module was already untidy, and is reported before it is committed. The nested modules (`examples`, `internal/goldeneye`, `internal/endtoend/testdata`) import none of the deleted packages and stay untouched. `google.golang.org/grpc` stays, because `internal/plugin` and `internal/ext` use it. `NOTICE` reproduces the Apache-2.0 attributions of the modules sqlc distributes, so its wazero block is deleted with the module, and the `google.golang.org/grpc` block stays.

### 8. Environment variables and debug settings
- Delete `internal/config/env.go` and the `config.addEnvVars()` call in `ParseConfig`. `SQLC_AUTH_TOKEN` is no longer read at all.
- `internal/shfmt/shfmt.go`: drop the `SQLC_AUTH_TOKEN` skip in `NewReplacer`. That skip existed so the Cloud token could not leak into a database URI. Without the Cloud it is just a variable, and `${SQLC_AUTH_TOKEN}` expands like any other.
- `internal/sqlcdebug/sqlcdebug.go`: drop the `processplugins` row from `Settings`. An unknown key in `SQLCDEBUG` is already ignored, so `SQLCDEBUG=processplugins=0` becomes a no-op. `sqlcdebug_test.go` used `processplugins` as its only setting with a default. Its "unset key returns its registered default" block in `TestSettingValue` is rewritten to check that `dumpcatalog`, which is unset and has no default, returns `""` and `IsSet() == false`. The `processplugins=0` input in `TestParse` is plain string parsing and stays. This edits an existing unit test. It does not add one.

### 9. End-to-end harness
- `case_test.go`: drop `Exec.Process`. `endtoend_test.go`: drop the `osexec.LookPath(args.Process)` skip and the `osexec` import if it goes unused. Only the four deleted `process_plugin_*` cases set it. Keep `SQLC_DUMMY_VALUE`, `OS` and the rest.
- *Superseded by the user's decision of 2026-12-20 (Decision 1):* the earlier draft also made `TestFormat` (`fmt_test.go`) and `TestValidSchema` (`ddl_test.go`) skip cases whose config is expected to fail. That skip only existed for the new error cases, which are no longer added, so both files stay unchanged. No committed case has an unparseable config, so the two tests keep calling `t.Fatal` on a parse error.
- `TestJsonSchema` checks only `sqlc.json` files, and both schemas allow unknown properties. So the cloud-stripped configs still validate.

### 10. TestReplay contexts
- **base, managed-db, core**: no case is added, and no case needs `"contexts"`. A config with a removed key would fail in `readConfig`, before `MutateConfig` adds servers in `managed-db` and before any experiment matters in `core`, so the error is the same in every context. Task 14.5 checks it by hand.
- Retained cases generate identical code in every context, because no removed branch ran for `postgresql`. The five cases whose config loses its `cloud:` block never read `Cloud` during `generate`, `vet` or analysis. The only effect is on `internal/analyzer`'s cache key, which hashes `json.Marshal(config.Config)`, so cached managed-db analyses miss once (Risks).
- The deleted `process_plugin_sqlc_gen_json` was `base`-only. The other six plugin cases skipped unless their binary or network was available.

### 11. What changes in committed files
- **Generated goldens:** none are modified. The 7 plugin case directories and their goldens are deleted. No golden is added (user decision, Decision 1).
- **Case configs:** `cloud:` is removed from `invalid_insert_unknown_column/postgresql/pgx/sqlc.json`, `coalesce_as/postgresql/pganalyze/sqlc.json`, `nested_select/postgresql/pgx/sqlc.yaml`, `insert_select_case/postgresql/pgx/sqlc.yaml` and `cte_recursive_subquery/postgresql/pgx/sqlc.yaml`, and from the five example configs `examples/{authors/sqlc.yaml,booktest/sqlc.json,jets/sqlc.json,batch/sqlc.json,ondeck/sqlc.json}`.
- **JSON schemas:** `internal/config/v_one.json` loses `properties.cloud`. `internal/config/v_two.json` loses `properties.cloud`, `properties.plugins` and `properties.sql.items.properties.codegen`.
- **For existing users:** generated Go and JSON are unchanged. `sqlc init` writes a skeleton without the `cloud:`, `plugins: []` and `options: {}` keys it used to emit. `sqlc --help` no longer lists `push` and `verify`.

### 12. Documentation
- Delete `docs/guides/{plugins,privacy,migrating-off-hosted-managed-databases,migrating-to-sqlc-gen-kotlin,migrating-to-sqlc-gen-python}.md`, `docs/howto/{push,verify}.md` and `docs/reference/language-support.md`. `privacy.md` describes upstream's hosted services (sqlc.dev, play.sqlc.dev, app.sqlc.dev), which pgc does not run. `language-support.md` is a table of plugin languages and removed engines. Trimming it would leave a one-row table, so it is deleted.
- Keep `docs/howto/managed-databases.md`, but trim it. Managed databases still work, and this is the only page that documents `servers:` (user decision, Decision 1). Its `toc.yaml` entry moves from the "sqlc Cloud" section, which is deleted, to "How-to Guides".
- Edit the pages that mention the removed features, and turn the three changelog links to deleted pages into plain text (tasks group 11). Two more edits make the kept examples and the intro correct. The `vet.md` managed-database example gets the `servers:` block it needs, as the other managed examples have; without it `dbmanager` fails with `no PostgreSQL database server found`. The `managed-databases.md` intro no longer says managed databases power "verification".

## Risks / Trade-offs

- [A user's config still has `cloud:` copied from upstream examples, so it stops parsing] → The error names the field and line, and the fix is deleting the block. pgc has no users who depend on it yet.
- [`go mod tidy` changes more than the two removed modules, because `go.mod` was already untidy] → Task 12.1 reviews `git diff go.mod go.sum`, and any line that is not a removal is reported before it is committed.
- [A Go program that imports `github.com/nikolayk812/pgc` and relied on wazero arriving through it must now require wazero itself] → pgc's packages are `internal/` apart from `pkg/cli`, so no importer can have used wazero through pgc's API.
- [Dropping `Settings.Codegen` handling could change the JSON golden] → Decision 4 keeps an empty `plugin.Codegen{}`. `codegen_json` and the other `gen: json` cases pin it byte for byte.
- [Removing `usesDriverTypes` changes Go imports for PostgreSQL] → It was false for `postgresql`, so the removed block never ran. All Go goldens pin this.
- [Cached managed-db analyses are invalidated once, because the config JSON in the cache key no longer has `cloud`/`plugins`/`options`] → The cache is safe to delete and rebuilds itself. A new sqlc binary already invalidates it, since the binary is an implicit input.
- [A `${SQLC_AUTH_TOKEN}` placeholder in a database URI now expands] → No Cloud token exists any more, so nothing secret is behind it.

## Migration Plan

Users drop `cloud:`, `plugins:`, `options:` and any `codegen:` entries from their configs, and replace plugin-based generation with `gen.go` or `gen.json`. CI scripts drop `sqlc push`/`sqlc verify` steps and `SQLC_AUTH_TOKEN`. To roll back, revert the commit. No data or cache migration is needed.

## Open Questions

None. The user resolved all six open questions of the first draft; they are recorded under Decision 1.
