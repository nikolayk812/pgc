# Design

## Context

See proposal.md for why. The repository is sqlc at upstream `2f30206`, with only the module path renamed. Seven engines live side by side:

- Each removed engine is self-contained under `internal/engine/<engine>/`: parser, converter to `internal/sql/ast`, legacy catalog, `Dialect()` seed, `dialect/*.jsonl`, and for SQLite an `analyzer/`. Its goldeneye generator is self-contained under `internal/goldeneye/<engine>/`. No surviving package imports one, except for a handful of switch statements (listed below).
- The engine-agnostic layers (`internal/sql/ast`, `internal/sql/catalog`, `internal/core`, `internal/compiler`, `internal/codegen`) import no engine package. They do name engines through the `config.Engine*` constants and plain strings, in branches that compile without the engine packages.
- `internal/core` keeps its catalog in an in-process SQLite database through `github.com/ncruces/go-sqlite3`. That dependency is not engine support, and it stays.
- About 290 of the 1031 end-to-end cases are for removed engines. `testdata-deletions.txt` in this change lists them.

Every file that imports a removed engine or test helper, outside the directories being deleted:

| File | Imports |
|---|---|
| `internal/compiler/engine.go` | clickhouse, dolphin, duckdb, googlesql, mssql, sqlite, sqlite/analyzer |
| `internal/cmd/parse.go` | clickhouse, dolphin, duckdb, googlesql, mssql, sqlite |
| `internal/cmd/fmt.go` | dolphin, sqlite |
| `internal/cmd/vet_sqlite.go` | sqlite3ext, go-sqlite3/driver |
| `internal/goldeneye/cmd/goldeneye/main.go` | goldeneye clickhouse, duckdb, mssql, mysql, spanner, sqlite |
| `internal/core/analyzer/bench_test.go` | googlesql |
| `internal/endtoend/fmt_test.go` | dolphin, sqlite |
| `internal/x/expander/expander_test.go` | dolphin, sqlite, sqltest docker/native MySQL |
| `internal/endtoend/endtoend_test.go` | sqltest docker/native `StartMySQLServer` |
| `internal/endtoend/ddl_test.go` | sqltest/local `MySQL` |
| `internal/endtoend/vet_test.go` | sqltest `CreateSQLiteDatabase`, sqltest/local `MySQL` |

## Goals / Non-Goals

**Goals:**
- Delete every directory and file whose only purpose is a removed engine.
- Change surviving files only where they would otherwise fail to compile, or, in tooling, where they would start a database that no longer exists.
- Keep every PostgreSQL golden byte-identical, so the change shows up in generated code as nothing at all.

**Non-Goals:**
- Removing engine names, constants or branches that still compile (see Decision 3).
- Any change to `internal/sql/ast`, `internal/sql/catalog`, `internal/core`, the PostgreSQL engine, or `internal/codegen`.

## Decisions

### 1. Settled by the user (not reopened)
- Only PostgreSQL stays. clickhouse, dolphin (MySQL), duckdb, googlesql (Spanner), mssql and sqlite are removed.
- Prefer deleting whole directories and files to editing many files. Edits to shared files are the minimum needed to compile and pass the tests.
- Keep the codebase structure. The engine-agnostic layer, including the Postgres-to-generic AST conversion, the compiler, the catalog and the analysis core, stays as it is. Nothing is collapsed, inlined, renamed or moved.
- Minimise the diff to surviving files, so that upstream sqlc changes keep merging and existing mappings are kept.
- Once everything is deleted, all the tests pass.

The user also chose these on 2026-12-19, answering what were open questions 1, 2, 3, 5 and 11:
- **Dead code that still compiles stays** (former questions 2 and 3, "Leave it"). Code that only names the removed engines, without importing a deleted package, stays as it is. That covers the Go codegen type mappers, the `go_type.go` switch, `driver.go`, `driverTypes`, the `go-sql-driver-mysql` template and the MySQL `sql_driver` options. It also covers the `config.Engine*` constants, the JSON schema `engine` enums, the MySQL/SQLite paths in `vet.go` (with its `go-sql-driver/mysql` import), `createdb.go`, `dbmanager`, `quickdb`, `sql/preprocess`, and the compiler's SQLite selector. See Decision 3.
- **The existing error message** (former question 1, "Existing message"). A config naming a removed engine reuses `error creating compiler: unknown engine: <engine>`. No dedicated message or config check is added. See Decision 4.
- **Docs: delete the tutorials only** (former question 5, "Delete tutorials only"). Delete the MySQL and SQLite tutorials, their `toc.yaml` entries and their `index.md` links. Every other page stays.
- **Update both CLAUDE.md files** (former question 11, "Update them"). `/CLAUDE.md` and `internal/endtoend/CLAUDE.md` are trimmed to PostgreSQL-only as part of this change.
- **No new tests; the change is cleanup only (user, 2026-12-19).** The change adds no end-to-end case, no `*_test.go` and no golden. It is verified by the existing suites still passing after the cleanup: build, vet, `go test ./...`, `TestReplay` base/core/managed-db against the baseline, and the nested-module builds. The behaviour for removed engines (Decision 4) follows from the deletions and is not pinned by a new case.

### 2. The edit rule for surviving files
A surviving file is edited only to remove what references a deleted package: an import, a call, or a `case` arm whose body calls into a deleted package. An arm or block that names only `config.Engine*` constants or engine strings stays. This keeps every hunk a pure deletion next to code that upstream still has, so merges conflict only where upstream changes the deleted lines. Those conflicts are resolved by deleting again.

Two exceptions, each one line in a file that has to be edited anyway: the two `parse` error strings (Decision 7) and the `sqlc-test-setup` usage line (Decision 11).

### 3. What stays as dead-but-compiling code
Once the compiler rejects the removed engines (Decision 4), none of this can run. It stays because deleting it would edit files that are hot upstream and that the rule does not force us to touch:

| Kept | Why it stays |
|---|---|
| `config.EngineMySQL`, `EngineSQLite`, `EngineClickHouse`, `EngineGoogleSQL`, `EngineMSSQL`, `EngineDuckDB` in `internal/config/config.go` | Referenced from about 15 files (`vet.go`, `createdb.go`, `analyze.go`, `dbmanager/client.go`, `sql/preprocess/dialect.go`, `compiler/{expand,analyze,output_columns}.go`, tests). Removing them would edit all of those. |
| `engine` enums (`postgresql`, `mysql`, `sqlite`) in `internal/config/v_one.json` and `v_two.json` | Nothing checks them at runtime. `TestJsonSchema` never looks at `Result.Valid()`. Settled in Decision 1. |
| The `case config.EngineClickHouse, EngineGoogleSQL, EngineMSSQL, EngineDuckDB: c.coreAnalysis = true` block in `NewCompiler` | Names constants only. With it, those engines reach `initCore`'s `default`, which gives the same error as the legacy path. |
| `newSQLiteSelector` and the SQLite/MySQL branches in `internal/compiler/{selector,expand,expand_core,parse_core,analyze,output_columns}.go`, and `selector_test.go` | No engine imports. The unit test still passes. |
| The MySQL/SQLite paths in `internal/cmd/vet.go`, including `_ "github.com/go-sql-driver/mysql"` and the `mysql` CEL variable, plus `createdb.go`, `internal/dbmanager/client.go` and `internal/quickdb/mysql.go` | They compile on their own. Because of the blank import, `go-sql-driver/mysql` stays in the root `go.mod`. |
| `internal/sql/preprocess/dialect.go` entries for MySQL, SQLite and ClickHouse | Constants only. |
| `internal/codegen/golang/{clickhouse,duckdb,googlesql,mssql,mysql,sqlite}_type.go`, the `go_type.go` switch, the `driver.go` constants, `driverTypes` in `imports.go`, `templates/go-sql-driver-mysql/` and the MySQL `sql_driver` options | Codegen gets the engine as a string in the plugin `GenerateRequest` and imports no engine package. It is also the package upstream changes most. Deleting the mappers would edit `go_type.go`, `driver.go`, `imports.go` and `gen.go` for no gain in behaviour. Settled in Decision 1. |
| `protos/vet/vet.proto` MySQL explain messages | Part of the vet protocol. |

### 4. One point where removed engines are rejected
`compiler.NewCompiler` and `initCore` already end with `default: return ... fmt.Errorf("unknown engine: %s", ...)`. Removing the `EngineSQLite` and `EngineMySQL` arms from `NewCompiler`, and the six removed arms from `initCore`, sends every removed engine there. `generate`, `vet`, `compile` and `diff` all call it through `cmd.parse`, which prints `error creating compiler: <err>`. `analyze` calls it directly and wraps the error the same way. `bad_config/engine` already pins this message for `bad_engine`, so no new message, check or config validation is added.
- Alternative: add a check to `config.ParseConfig`/`Validate` with a dedicated message (for example `engine "mysql" is not supported; pgc supports only postgresql`). Rejected because it is new code in a shared file. The user chose the existing message (Decision 1).

### 5. Layer by layer, in build order
1. **config** (`internal/config`): no change (Decision 3).
2. **engine parser/converter** (`internal/engine`): delete `clickhouse/`, `dolphin/`, `duckdb/`, `googlesql/`, `mssql/`, `sqlite/`. This deletes their `dialect/` seeds too, which is allowed because the seeds are only ever regenerated, never hand-edited. `internal/engine/postgresql/` is untouched.
3. **AST** (`internal/sql/ast`): no change. Node types that only the removed converters produced stay, because they are part of the shared AST upstream.
4. **catalog and analysis core** (`internal/sql/catalog`, `internal/core`, `internal/core/seed`): no change. Comments that mention other engines stay. `internal/core/analyzer/bench_test.go` holds only `Benchmark*` functions built on the GoogleSQL parser and dialect, and is deleted (open question 10).
5. **compiler** (`internal/compiler/engine.go`): remove the imports of `engine/clickhouse`, `dolphin`, `duckdb`, `googlesql`, `mssql`, `sqlite` and `sqliteanalyze`. Remove the `case config.EngineSQLite:` and `case config.EngineMySQL:` arms of the `NewCompiler` switch, and the `EngineSQLite`, `EngineMySQL`, `EngineClickHouse`, `EngineGoogleSQL`, `EngineMSSQL` and `EngineDuckDB` arms of the `initCore` switch. Nothing else in the file changes, the doc comment on `WithCoreAnalysis` included.
6. **codegen** (`internal/codegen`): no change (Decision 3).
7. **cmd** (`internal/cmd`):
   - `parse.go`: remove six imports and the `mysql`, `sqlite`, `clickhouse`, `googlesql`, `mssql`/`sqlserver` and `duckdb` arms. Change the two hint strings (Decision 7). Remove the six `# Parse <X> SQL` example pairs from the command's `Long` help.
   - `fmt.go`: remove the `dolphin` and `sqlite` imports and the `EngineSQLite` and `EngineMySQL` arms of `newQueryFormatter`. Those engines then get the existing `sqlc fmt does not yet support the %s engine` warning.
   - `vet_sqlite.go`: delete the file. Its two blank imports only registered the user-facing SQLite driver and the FTS5/R*Tree extensions. `internal/core/catalog.go` still registers the `sqlite3` driver for the core.
   - `analyze.go`, `vet.go`, `createdb.go`: no change.
8. **Shared helpers**: delete `internal/sqlite3ext/`, plus `internal/sqltest/mysql.go`, `internal/sqltest/sqlite.go`, `internal/sqltest/docker/mysql.go`, `internal/sqltest/native/mysql.go` and `internal/sqltest/local/mysql.go`. The root `internal/sqltest` package then has no Go files, only its `docker`, `local` and `native` subpackages, which is fine. `local/id.go` stays because `local/postgres.go` uses it.

### 6. Test harness edits (`internal/endtoend`, `internal/x/expander`)
- `endtoend_test.go` (`TestReplay`): remove `mysqlURI`, its `MYSQL_SERVER_URI` lookup, the `docker.StartMySQLServer` and `native.StartMySQLServer` blocks, and the `mysql` entry in the `managed-db` `c.Servers`. Reduce the `postgresURI == "" || mysqlURI == ""` guards to `postgresURI == ""`, drop the `MySQL available` log line, and reduce `Enabled` to `postgresURI != ""`. The `case config.EngineMySQL:` and `case config.EngineSQLite:` arms in the `Mutate` switch stay (Decision 2).
- `fmt_test.go` (`TestFormat`): remove the `dolphin` and `sqlite` imports and the `EngineMySQL` and `EngineSQLite` arms. Those configs hit the existing `default: return`.
- `ddl_test.go` (`TestValidSchema`): remove the `case config.EngineMySQL: local.MySQL(t, schema)` arm of the inner switch. The outer `case config.EngineMySQL: // pass` stays and becomes a no-op subtest. No MySQL case remains anyway.
- `vet_test.go` (`TestExamplesVet`): remove the `sqlite` and `mysql` `findSchema` blocks and the `internal/sqltest` import.
- `internal/x/expander/expander_test.go`: remove `MySQLColumnGetter`, `SQLiteColumnGetter`, `TestExpandMySQL`, `TestExpandSQLite` and the imports of `go-sql-driver/mysql`, `ncruces/go-sqlite3`, `engine/dolphin` and `engine/sqlite`. `TestExpandPostgreSQL` is unchanged.

### 7. `sqlc parse` messages
`parse.go` has to be edited anyway, and leaving its hints would tell users to pass dialects that now fail. `--dialect flag is required (postgresql, mysql, ...)` becomes `--dialect flag is required (postgresql)`, and `unsupported dialect: %s (use postgresql, mysql, ...)` becomes `unsupported dialect: %s (use postgresql)`. `analyze.go` is not edited: a removed dialect still maps to its `config.Engine*` constant and fails in the compiler with `error creating compiler: unknown engine: <engine>`. Its `unsupported dialect` hint for unknown dialects goes stale (open question 4).

### 8. End-to-end testdata
- Delete every directory in `testdata-deletions.txt`. The list was generated by reading each case's `sqlc.{json,yaml,yml}` `engine` fields (v1 configs with no engine count as PostgreSQL), or the `--dialect` argument of a config-less `exec.json`. It keeps the highest directory that holds no PostgreSQL case. Three irregular names are on it: `analyze_types/bigquery` (GoogleSQL), `overrides_go_struct_tags/invalid_tags` (MySQL) and `update_set/myql` (MySQL). No PostgreSQL case references a file inside a deleted directory. The only `../` references are in `overrides_config/v2/yaml/*`, which point at `overrides_config/`.
- `bad_config/engine` (`bad_engine`) stays.
- `overrides_global_engine`, the one mixed case, is trimmed rather than deleted. Remove the `mysql` and `sqlite` entries from `sql:` in its `sqlc.yaml` and delete its `mysql/` and `sqlite/` output directories. Its global overrides scoped to `engine: mysql` and `engine: sqlite` stay, and are now checked to be ignored by the PostgreSQL query set. `pg/` is unchanged: overrides scoped to other engines never applied to it, and with one engine left `usesMultipleEngines` is false, which only relaxes a check. See open question 9.
- `internal/endtoend/testdata/go.mod`: `go mod tidy` drops the drivers only deleted goldens imported (`go-sql-driver/mysql`, `hexon/mysqltsv`, `duckdb-go`, `cloud.google.com/go/spanner`, `microsoft/go-mssqldb` and their indirects). `sqlc-testdata` stays, because PostgreSQL goldens import it.

### 9. How each test and `TestReplay` context handles the change
No context gains a case. Each runs only the retained corpus (Decision 1, no new tests).
- **base**: retained cases generate exactly what they did before.
- **managed-db** (needs `POSTGRESQL_SERVER_URI` or Docker): the context now adds only the `postgres` server. The surviving `Mutate` arms for `mysql`/`sqlite` match no remaining case. Results should equal the baseline from task 1.1.
- **core** (`SQLC_TEST_CORE=1`, `SQLCEXPERIMENT=coreanalyzer`): opt-in, and already disagrees with base in places, so it is compared with its own baseline from task 1.1. The deleted cases drop out, and no retained case may start failing.
- **TestFormat**, **TestValidSchema**: only PostgreSQL configs remain, plus `bad_config/engine`, which already falls through to their `default`/no-op arms.
- **TestJsonSchema**: walks only `sqlc.json` files and never checks validity. It is unaffected.
- **TestExamples**, **TestExamplesVet**: run on the trimmed examples (Decision 10).
- No golden file changes. Any retained case whose output differs after the change is a bug in the change. Do not regenerate it.

### 10. Examples module (`examples/`)
- Delete `authors/{clickhouse,duckdb,googlesql,mssql,mysql,sqlite}`, `booktest/{mysql,sqlite}`, `ondeck/{mysql,sqlite}` and `examples/internal/` (its `local` package serves only the ClickHouse, SQL Server and Spanner tests).
- Edit `authors/sqlc.yaml`, `booktest/sqlc.json` and `ondeck/sqlc.json` to drop the query sets for the deleted directories. In `authors/sqlc.yaml`, keep `cloud`, the `postgresql` query set and `rules` as they are.
- `go mod tidy` in `examples/` drops `clickhouse-go`, `duckdb-go`, `go-sql-driver/mysql`, `spanner`, `go-sql-spanner`, `go-mssqldb`, and `google.golang.org/api`/`grpc` if nothing else needs them. Remove the stale DuckDB/cgo sentence from the `go.mod` header comment.

### 11. Tooling
- **goldeneye** (`internal/goldeneye`): delete `clickhouse/`, `duckdb/`, `mssql/`, `mysql/`, `spanner/` and `sqlite/`. In `cmd/goldeneye/main.go`, remove their six imports and six rows of `engines`, and the three entries of `installers`, leaving `var installers = map[string]installer{}`. The `install` command and the `engine.dir`/`engine.cases` fields stay, so upstream changes there merge. The `usage` text stays (open question 4). `go mod tidy` drops `spanner`, `go-sql-driver/mysql`, `go-mssqldb`, `google.golang.org/api`, `grpc` and `protobuf` if unused.
- **sqlc-test-setup** (`cmd/sqlc-test-setup`): delete `clickhouse.go`, `mssql.go`, `omni_ipv6.go`, `v6to4/`, `ipv6_linux.go`, `ipv6_other.go`, `detach_unix.go` and `detach_other.go`. After the deletions only Spanner Omni, ClickHouse and SQL Server use the last four. In `main.go`:
  - remove the `omni*` constants, types and functions (`omniBinary`, `omniBinaries`, `omniDir`, `omniRelease`, `omniLauncher`, `installSpannerOmni`, `extractTarGz`, `startSpannerOmni`, `omniReady`, `omniListDatabases`, `rawCodec`, `waitForSpannerOmni`)
  - remove the MySQL functions (`isMySQLVersionOK`, `installMySQL`, `startMySQL`, `ensureMySQLDirs`, `startMySQLDaemon`, `mysqlReady`, `waitForMySQL`, `verifyMySQL`, `mysqlInitialized`)
  - remove the `mysql`, `clickhouse`, `mssql` and `spanner` branches of `runInstall` and `runStart`, and their imports
  - set `allServices` to `[]string{"postgresql"}` and `usage` to `usage: sqlc-test-setup <install|start> [postgresql ...]`

  The PostgreSQL functions stay where they are, untouched. See open question 7.
- **CI** (`.github/workflows`): in `ci.yml`, the `test` job installs and starts `postgresql` only and drops `MYSQL_SERVER_URI`. The `examples` job runs `install postgresql`/`start postgresql` and keeps only `POSTGRESQL_SERVER_URI`. Comments that name MySQL or DuckDB change to say PostgreSQL. In `gen.yml`, delete the `mysql`, `clickhouse`, `sqlite`, `mssql`, `spanner` and `duckdb` jobs.
- **docker-compose.yml**: delete the `mysql`, `clickhouse`, `mssql` and `spanner` services.
- **Makefile**: delete the `mysqlsh` target and its `.PHONY` entry, and drop `MYSQL_SERVER_URI="invalid"` from `test-managed`.
- **devenv.nix**: drop `pkgs.mysql-shell`.
- **Docs**: delete `docs/tutorials/getting-started-mysql.md` and `getting-started-sqlite.md`, their two entries in `docs/toc.yaml` and their two links in `docs/index.md`. `internal/docs` `TestDocs` fails on a dangling toc entry or link. Other pages stay (Decision 1).
- **CLAUDE.md** and **internal/endtoend/CLAUDE.md**: drop the MySQL, ClickHouse, SQL Server, Spanner, SQLite and DuckDB instructions (Decision 1).

### 12. Modules
Run `go mod tidy` in the root, `examples`, `internal/goldeneye` and `internal/endtoend/testdata` modules after the deletions. The root module should drop `sqlc-dev/darkwing`, `doubleclick`, `marino`, `meyer`, `teesql`, `zetajones`, and indirects such as `antlr4-go/antlr` if nothing else needs them. It keeps `go-sql-driver/mysql` (vet.go) and `ncruces/go-sqlite3` (core). The `go-module-identity` delta covers this.

## Risks / Trade-offs

- [A reference to a deleted package hides behind a build tag (`examples`, OS-specific) and only fails in CI] → Verify with `go vet --tags=examples ./...` at the root and in `examples/`, as well as the plain build. Also grep for each deleted import path.
- [A retained PostgreSQL case depends on a file inside a deleted directory] → Checked: none does. `TestReplay/base` with no golden changes confirms it.
- [Dead branches confuse readers ("why does vet.go open MySQL?")] → Accepted for merge-friendliness. Decision 3 lists them, so a later change can remove them on purpose.
- [Upstream changes to a deleted engine or case conflict on merge] → Resolve by keeping the deletion. Upstream changes to shared files that touch a deleted `case` arm conflict on that arm only.
- [`go.mod` conflicts when upstream bumps a dropped parser module] → Resolve by re-running `go mod tidy`.
- [The generic `unknown engine: mysql` message doesn't say why] → Accepted by the user (Decision 1). No golden pins it, so changing it later touches only `internal/compiler/engine.go`.
- [Leaving `go-sql-driver/mysql` in the root module keeps a dependency pgc doesn't need] → Accepted under Decisions 1 and 2. A later, separate change can remove it.

## Migration Plan

pgc has no users. Do the work on a branch as one change: deletions first, then the edits that make it compile, then tidy, then verification against the baseline. Roll back by reverting the commit. No generated code changes for PostgreSQL configs.

## Open Questions

Each one has a recommended default, which the plan, specs and tasks already assume. The questions keep their original numbers so that references elsewhere still resolve. Questions 1, 2, 3, 5 and 11 were answered by the user on 2026-12-19, and those answers are now settled decisions (see Decision 1).

- **Q4. Stale user-facing text in files not otherwise edited**: `analyze.go`'s `--dialect` help and `unsupported dialect` hint, goldeneye's `usage` and `install` messages, comments naming other engines. (a) Leave them (recommended; only `parse.go`'s two hints change, because that file is edited anyway). (b) Update them all to name only PostgreSQL.
- **Q6. Examples.** (a) Delete the examples for removed engines and trim the three configs (recommended). (b) Keep them, which breaks `TestExamples` because their configs would fail to compile.
- **Q7. sqlc-test-setup.** (a) Trim it to PostgreSQL as in Decision 11 (recommended: it is test infrastructure for removed databases). (b) Leave it untouched and only change CI to name `postgresql`. That is no diff, but the tool keeps installing four databases by default.
- **Q8. CI, docker-compose, Makefile, devenv.** (a) Remove the other databases as in Decision 11 (recommended). (b) Leave them.
- **Q9. `overrides_global_engine`.** (a) Trim it to the PostgreSQL query set, keeping the overrides scoped to other engines (recommended: keeps coverage of engine-scoped overrides). (b) Delete it.
- **Q10. `internal/core/analyzer/bench_test.go`.** (a) Delete it (recommended: benchmarks only, built on GoogleSQL). (b) Port it to the PostgreSQL parser and dialect, which means rewriting its schema and queries.
