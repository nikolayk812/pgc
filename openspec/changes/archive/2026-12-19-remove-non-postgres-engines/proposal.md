# Proposal

## Why

pgc is a fork of sqlc that will only ever target PostgreSQL. Later changes will add index information to the catalog and static checks on queries. Six other engines come with the copy: their parsers, dialect seeds, goldeneye generators, test helpers, examples and about 290 end-to-end cases. All of that has to be built, tested and kept in step with work that never touches it. Removing it now, before the Postgres-only work starts, keeps that work small. Deleting whole directories, rather than rewriting shared files, keeps later merges from upstream sqlc cheap.

## What Changes

- **BREAKING** These engines are removed: MySQL (`internal/engine/dolphin`), SQLite (`internal/engine/sqlite`), DuckDB (`internal/engine/duckdb`), ClickHouse (`internal/engine/clickhouse`), SQL Server (`internal/engine/mssql`) and Spanner/GoogleSQL (`internal/engine/googlesql`). Their dialect seeds go with them, because the seeds live under each engine's `dialect/` directory.
- **BREAKING** A config whose `engine` is `mysql`, `sqlite`, `duckdb`, `clickhouse`, `mssql` or `googlesql` now fails with the error any unknown engine already gets: `error creating compiler: unknown engine: <engine>`. As a side effect of the removal, `sqlc parse` and `sqlc analyze` reject those dialects, and `sqlc fmt` leaves their query files unchanged with its existing "does not yet support" warning.
- These are deleted along with the engines: the goldeneye packages for the six engines, the MySQL and SQLite test helpers in `internal/sqltest`, `internal/sqlite3ext`, the end-to-end cases and examples for the removed engines, ClickHouse/SQL Server/Spanner/MySQL support in `cmd/sqlc-test-setup`, the removed databases in `docker-compose.yml` and the CI workflows, and the MySQL and SQLite tutorials.
- The Go parser modules only the removed engines used leave `go.mod`: `sqlc-dev/darkwing`, `sqlc-dev/doubleclick`, `sqlc-dev/marino`, `sqlc-dev/meyer`, `sqlc-dev/teesql` and `sqlc-dev/zetajones`. The database drivers only examples and goldens used leave the nested modules.
- Generated code for PostgreSQL does not change. Every retained end-to-end golden stays byte for byte the same.

Out of scope:
- Simplifying, collapsing or renaming the engine-agnostic layers (`internal/sql/ast`, the Postgres-to-generic AST conversion, `internal/sql/catalog`, `internal/core`, `internal/compiler`, `internal/codegen`). They stay as they are, so upstream changes still merge.
- Removing engine names and engine-specific branches that still compile in surviving files: the `config.Engine*` constants, the MySQL/SQLite paths in `internal/cmd/vet.go`, `createdb.go`, `internal/dbmanager`, `internal/quickdb`, `internal/sql/preprocess`, the compiler's SQLite selector, and the MySQL/SQLite/ClickHouse/DuckDB/Spanner/SQL Server type mappers and templates in `internal/codegen/golang`. They are unreachable once the compiler rejects those engines.
- Rewriting the docs pages that mention other engines in passing (config reference, how-tos, changelog).
- New tests of any kind: no new end-to-end cases, `*_test.go` files or goldens. The change is cleanup only, verified by the existing suites still passing.
- Anything to do with indexes or new static checks.

## Capabilities

### New Capabilities
- `engine-support`: which database engines pgc accepts (PostgreSQL only), and the guarantee that removing the others leaves PostgreSQL output unchanged.

### Modified Capabilities
- `go-module-identity`: the requirement that every third-party `sqlc-dev` dependency keeps its path and version now applies only to the dependencies that remain. The six parser modules of the removed engines are dropped.

## Impact

- Deleted: 6 directories under `internal/engine/`, 6 under `internal/goldeneye/`, `internal/sqlite3ext/`, 5 files under `internal/sqltest/`, about 290 case directories under `internal/endtoend/testdata/`, 10 example directories plus `examples/internal/`, 2 tutorials, and several files in `cmd/sqlc-test-setup/`.
- Edited minimally: `internal/compiler/engine.go`, `internal/cmd/{parse,fmt}.go`, `internal/goldeneye/cmd/goldeneye/main.go`, the end-to-end harness (`endtoend_test.go`, `fmt_test.go`, `ddl_test.go`, `vet_test.go`), `internal/x/expander/expander_test.go`, `cmd/sqlc-test-setup/main.go`, three example configs, one mixed end-to-end case, `docs/toc.yaml`, `docs/index.md`, CI, `docker-compose.yml`, `Makefile`, `devenv.nix`, and `CLAUDE.md`.
- `go.mod`/`go.sum` in all four modules are tidied.
- No PostgreSQL user sees any difference in generated code. Users of the removed engines (pgc has none yet) get an explicit error.
