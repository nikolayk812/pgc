# Proposal

## Why

pgc generates Go, and JSON, through the generators built into the binary. It does not need other languages. Still, the fork carries all of upstream sqlc's ways to run external code generators (WASM modules through wazero, and child processes), its client for the hosted sqlc Cloud (`sqlc push`, `sqlc verify`, the `cloud:` block, `SQLC_AUTH_TOKEN`, the QuickDB gRPC client), and the Go type mappers of the six engines the last change removed. Nothing pgc does relies on any of this. It adds about a dozen packages and files that every change has to build and keep in step, seven end-to-end cases that download WASM from GitHub or need extra binaries installed, three CI workflows for other languages, and documentation for features pgc will never offer. Removing it all now, by deleting whole files and directories, keeps the fork small without restructuring anything that stays.

## What Changes

- **BREAKING** External code generators are removed. That covers the WASM runner (`internal/ext/wasm`), the process runner (`internal/ext/process`), and the plugin branch of `codegen()`. A config that declares top-level `plugins:` or `options:`, or a query set that declares `codegen:`, now fails while the config is parsed. sqlc's existing unknown-field error names the field (for example `line 2: field plugins not found in type config.Config`), and nothing is generated.
- **BREAKING** sqlc Cloud support is removed: the `sqlc push` command (and its `upload` alias) with `internal/bundler`, the `sqlc verify` command (it only checks against query sets pushed to sqlc Cloud), the `cloud:` config block in v1 and v2 configs, the `SQLC_AUTH_TOKEN` check, and the `internal/quickdb` and `internal/rpc` packages. A config with a `cloud:` block now fails with the same unknown-field error. `sqlc push` and `sqlc verify` become unknown commands. `SQLC_AUTH_TOKEN` is ignored.
- **BREAKING** `SQLCDEBUG=processplugins=0` no longer exists, because no process plugins remain to disable.
- Managed databases stay. They create databases on the `servers:` the user configures (`internal/dbmanager`), not on sqlc Cloud. So do `sqlc createdb`, `sqlc vet` with its database-backed rules, and the `managed-db` context of `TestReplay`. Only the error messages and doc text that point to the hosted service are removed.
- **BREAKING** (for Go importers of the module only) `github.com/tetratelabs/wazero` and `github.com/riza-io/grpc-go` leave the root `go.mod`.
- The Go type mappers for MySQL, SQLite, ClickHouse, DuckDB, Spanner/GoogleSQL and SQL Server are deleted from `internal/codegen/golang`, with the engine switch arms and constants that call them. So is the type-expression and driver-package code only those mappers used.
- These are deleted along with the features: the seven `process_plugin_*` and `wasm_plugin_*` end-to-end cases, `scripts/test-json-process-plugin`, `scripts/mirror-go-plugin`, the `test-json-process-plugin` and `remote-proto` Makefile targets, the Kotlin, Python and TypeScript CI workflows, and the plugin and Cloud documentation pages. The `cloud:` blocks that five end-to-end case configs and five example configs still carry are removed too.
- Generated code does not change. Every retained Go and JSON golden stays byte for byte the same. The JSON output keeps its `settings.codegen` object, whose fields (`out`, `plugin`, `options`, `env`, `process`, `wasm`) are always empty for the built-in generators.
- Engines: the change only touches PostgreSQL behaviour, the only engine pgc accepts. Every other engine is still rejected as before, with `error creating compiler: unknown engine: <engine>`.

Out of scope:
- `cmd/sqlc-gen-json`, the built-in `gen: go` and `gen: json` generators, `internal/codegen/json`, `internal/plugin`, `protos/plugin` and `internal/ext/handler.go`. They stay unchanged, including the `Codegen.process`/`Codegen.wasm` fields in the plugin protocol.
- Helpers in surviving files that only the WASM runner used, such as `cache.ExecDir`, `ActionCache.GetTree`/`PutTree` and `cache.SHA256Digest` in `internal/cache`. These are functions in shared files, not whole files.
- The MySQL `sql_driver` (`github.com/go-sql-driver/mysql`), its `copyfrom` template and the other MySQL/SQLite branches outside `internal/codegen/golang`'s type mappers. They stay as the previous change left them, and the user chose to remove them in a separate follow-up change.
- Rewriting the upstream release history in `docs/reference/changelog.md`. Only links to deleted pages are turned into plain text.
- New features, renames, package moves and refactors of the code that remains.

## Capabilities

There is no existing spec covering plugins, WASM, process plugins, push, verify or sqlc Cloud (`openspec/specs/` holds `catalog-indexes`, `engine-support` and `go-module-identity`), so the change has no REMOVED requirements. It records the resulting behaviour as two new capabilities and extends one existing one.

### New Capabilities
- `code-generators`: the code generators pgc runs (only the built-in `go` and `json`), the rejection of the plugin config keys, and the guarantee that their output is unchanged.
- `cloud-independence`: pgc has no hosted-service integration. There are no Cloud commands, the `cloud:` config is rejected, `SQLC_AUTH_TOKEN` is ignored, and managed databases run only on configured servers.

### Modified Capabilities
- `engine-support`: the requirement "The repository carries no code for removed engines" now also covers the Go type mappers in `internal/codegen/golang`.

## Impact

- Deleted directories: `internal/ext/wasm/`, `internal/ext/process/`, `internal/bundler/`, `internal/quickdb/` (including `v1/`), `internal/rpc/`, `internal/config/convert/`, `scripts/test-json-process-plugin/`, `scripts/mirror-go-plugin/`, and the 7 plugin case directories under `internal/endtoend/testdata/`.
- Deleted files: `internal/cmd/push.go`, `internal/cmd/verify.go`, `internal/config/env.go`, and `internal/codegen/golang/{mysql,sqlite,clickhouse,duckdb,googlesql,mssql}_type.go` plus `type_expr.go`. Also `.github/workflows/ci-{kotlin,python,typescript}.yml` and eight docs pages (`guides/plugins.md`, `guides/privacy.md`, `guides/migrating-off-hosted-managed-databases.md`, `guides/migrating-to-sqlc-gen-kotlin.md`, `guides/migrating-to-sqlc-gen-python.md`, `howto/push.md`, `howto/verify.md`, `reference/language-support.md`, plus their `toc.yaml` entries).
- Edited to remove only what refers to deleted code: in `internal/config/` (`config.go`, `v_one.go`, `v_two.go`, `v_one.json`, `v_two.json`), in `internal/cmd/` (`cmd.go`, `generate.go`, `process.go`, `shim.go`, `options.go`, `vet.go`), `internal/compiler/compile.go`, `internal/shfmt/shfmt.go`, `internal/sqlcdebug/sqlcdebug.go` (and its test), and in `internal/codegen/golang/` (`go_type.go`, `driver.go`, `gen.go`, `imports.go`). Also edited: the end-to-end harness (`case_test.go`, `endtoend_test.go`), 5 case configs and 5 example configs, `Makefile`, `NOTICE` (drops the wazero attribution), `.github/workflows/ci.yml`, `CLAUDE.md`, and the docs that mention the removed features.
- New tests: none. The user decided on 2026-12-20: "don't add new testcases for errors!" So no end-to-end case, `stderr.txt` golden or `*_test.go` is added for the removed config keys. The errors follow from the config parser's existing strict decoding, and are checked by hand before the change is merged. The 7 plugin cases are deleted, 5 case configs lose their `cloud:` block, and no golden changes.
- Dependencies: the root module is tidied with `go mod tidy`. `github.com/tetratelabs/wazero` (only the WASM runner imported it; the analysis core's `ncruces/go-sqlite3` does not need it) and `github.com/riza-io/grpc-go` (only `internal/quickdb`) leave `go.mod` and `go.sum`, along with any other module that is no longer needed. The nested modules are unchanged (design Decision 7).
- Users: no change to generated code. Configs that use `plugins:`, `options:`, `codegen:` or `cloud:` stop parsing and must drop those keys. Scripts that call `sqlc push` or `sqlc verify` break.
