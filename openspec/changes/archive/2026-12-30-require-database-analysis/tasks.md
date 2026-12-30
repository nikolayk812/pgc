# Tasks

Owner of all groups: `developer`. Files: `internal/compiler/engine.go`, `internal/compiler/parse.go`, `internal/cmd/vet.go`, `internal/engine/postgresql/analyzer/analyze.go` (one comment), `internal/endtoend/`, `internal/sqltest/docker/postgres.go`, `cmd/sqlc-test-setup/main.go`, `docker-compose.yml`, `docs/`, `CLAUDE.md`.

Rules for every task: smallest diff, no new test case, no `*_test.go` file added, no dead code removed. How the two answers are merged does not change: `combineAnalysis` in `internal/compiler/analyze.go` stays as it is at `HEAD`, and so do `find_params.go`, `resolve.go`, `output_columns.go` and `expand.go`. Ticked tasks are already in the working tree.

## 1. Ask PostgreSQL first (owner: developer)

- [x] 1.1 `internal/compiler/engine.go`, `NewCompiler`: require the database. In the PostgreSQL case, test the opt-out first (`conf.Analyzer.Database == nil || *conf.Analyzer.Database`). If the analyzer is wanted and `conf.Database == nil`, return `errors.New("no database configured: set database.uri to a PostgreSQL database with your schema applied, or set database.managed to true")`. `parse` in `internal/cmd/generate.go` adds the prefix `error creating compiler: `.
  - Do not put the check in `config.Validate`: `fmt` calls it and needs no database.
  - A query set with several generators prints the line once per generator. Leave that.
  - Covers "No database configured", "The database is not running" and "Migrations were not applied". No case is added for them, by the user's decision, and the `base` run opts out, so check them by hand.
  - Verify with a scratch project outside the repository: the exact stderr from the spec, exit code 1 and no files written for `generate`, `compile`, `diff` and `vet`; the connection error for a URI on a closed port; `relation "authors" does not exist` for an empty database, which stays empty; `sqlc fmt` and `sqlc parse` still work; `analyzer.database: false` still generates.

- [x] 1.2 `internal/compiler/parse.go`, the `c.analyzer != nil` branch of `parseQuery`: ask PostgreSQL first. Move lines and change as few as possible. Give each step a one-line comment, so that the order can be read in the code.
  1. `result, err := c.analyzer.Analyze(ctx, raw, rawSQL, c.schema, pre.Params)`; on an error, return it. `rawSQL` is the preprocessed statement. `pre.Params` is what `inference.Named` holds today. Error positions are now exact, because this text is the one `raw` was parsed from.
  2. `inference, _ := c.inferQuery(raw, rawSQL, pre)`, with the two existing nil and empty-query defaults.
  3. The existing `A_Star` search. If there is a star and `inference.Query == rawSQL`, return the existing `star expansion failed for query`. If there is a star and the query changed, call `Analyze` again with `inference.Query`, return its error, and replace `result`. An embed was rewritten to `table.*`, so it takes this path too; `count(*)` is not an `A_Star` and does not.
  4. `combineAnalysis(inference, result)`, unchanged. It must get the second result when there is one, because only that one has the same columns as the expanded SQL (`JOIN ... USING`).
  - The opt-out branch (`c.analyzeQuery`), `inferQuery`, `combineAnalysis` and the `Analyzer` interface do not change. The cache needs nothing: its key contains the query text, so the two requests are two entries.
  - Covers "A query PostgreSQL rejects fails", "An error in a query with a star points at the right place" and "A star that cannot be expanded fails".
  - Verify: `go test ./internal/endtoend -run 'TestReplay/managed-db'` fails only for the three cases of 3.3, and `TestReplay/base` passes.

- [x] 1.3 `internal/cmd/vet.go`, `Vet`: read the config through `opts.ReadConfig` instead of `readConfig`, so that the test contexts can change it (3.1). Nothing changes for CLI users. Verify: `go test --tags=examples ./internal/endtoend -run TestExamplesVet` passes.

- [x] 1.4 `internal/engine/postgresql/analyzer/analyze.go`: delete the comment `// TODO: Use PGX to do the lookup for basic OID types` above `formatType`. Nothing else changes. Verify: `go build ./...`.

- [x] 1.5 Use PostgreSQL 18.7 instead of 16 (`postgres:18.7`).
  - `docker-compose.yml`; the three mentions in `internal/sqltest/docker/postgres.go`; the `docker run` line in `docs/tutorials/getting-started-postgresql.md`; "PostgreSQL 16" under "Database Services" in `CLAUDE.md`.
  - `docs/howto/ci-cd.md`: both `postgres-version: "16"`, if `sqlc-dev/action-setup-postgres` supports 18. Use `"18"` if it accepts only major versions.
  - Do not change `.github/workflows/gen.yml` or `internal/goldeneye`: the function lists are generated from 16. The PostgreSQL that CI installs is task 1.7.
  - An existing container `sqlc_sqltest_docker_postgres` is reused as it is, so the tests would still run on 16. The user removes it once; do not remove it yourself.
  - Verify, with a new container: `SHOW server_version` returns 18.7, and `go test --tags=examples -timeout 20m ./...` passes with no golden changed. If a golden changes, stop and report. `grep -rnE "postgres:16|PostgreSQL 16" docs docker-compose.yml CLAUDE.md internal/sqltest` finds nothing outside `changelog.md`.

- [x] 1.6 Cut the change down to the tasks above. Everything that changed how PostgreSQL's types and names are merged goes back to `HEAD`.
  - Restore `internal/compiler/analyze.go` and `internal/sql/catalog/public.go`. Restore `internal/engine/postgresql/analyzer/analyze.go`, except for the comment deleted in 1.4. Restore `pgDefaultValue` in `internal/cmd/vet.go`. In `parse.go`, call `combineAnalysis` as a function.
  - Restore `go/query.sql.go` in `coalesce/postgresql/pgx/v5`, `select_text_array/pgx/v5` and `unnest/postgresql/pgx/v5`, and delete the untracked `exec.json` in each.
  - **Stop and report, without regenerating anything,** if a golden other than the three of 3.3 differs from `HEAD`.
  - Verify: `git diff HEAD --stat -- internal` lists only `cmd/vet.go`, `compiler/engine.go`, `compiler/parse.go`, `endtoend/endtoend_test.go`, `engine/postgresql/analyzer/analyze.go`, `sqltest/docker/postgres.go` and the three files of 3.3. `git status --short internal` shows no untracked file. `grep -rnE "applyType|catalogType|HasType|pairColumns|typeQuery" internal --include='*.go'` finds nothing. Then run group 4.

- [x] 1.7 `cmd/sqlc-test-setup/main.go`: install PostgreSQL 18.7 instead of 18.2 in CI. Set `pgVersion` to `"18.7.0"`, replace both `SHA256` values in `pgBinaries`, and correct the version in the comment about the top-level directory of the archive.
  - Download both archives, for `x86_64` and `aarch64`, from the URLs in `pgBinaries`. Compute each checksum from the downloaded file, and compare it with the one published next to the release, if there is one. If there is no 18.7.0 release, stop and report.
  - `.github/workflows/ci.yml` does not change: it runs this tool.
  - Verify in a Linux container, Ubuntu 24.04 like CI, as a user that is not root (`initdb` refuses root) and has `sudo`: `go run ./cmd/sqlc-test-setup install` and `start` both succeed, a second run of each changes nothing, and `SHOW server_version` returns 18.7. `grep -rn "18\.2" cmd .github CLAUDE.md docs --exclude=changelog.md` finds nothing.
  - An existing local installation is not upgraded, because `install` skips what is already there. CI runners start empty.

## 2. Docs (owner: developer)

- [x] 2.1 `docs/reference/config.md`: say that `database` is required, that with `uri` the user applies the schema before running pgc, and that `analyzer.database: false` uses the older in-memory analysis and is planned for removal. The JSON schema (`internal/config/v_two.json`) does not change. Verify: the text matches the error message in 1.1.

- [x] 2.2 `docs/tutorials/getting-started-postgresql.md`: before "Generating code", start PostgreSQL in Docker and load `schema.sql` with `psql`; add `database.uri` to the config; drop the claim that sqlc has no dependencies. Verify by following the page in a scratch directory.

- [x] 2.3 Other pages. Verify: `grep -rn "opt-in\|built-in query analysis\|without a database" docs --include='*.md'` finds nothing outdated outside `changelog.md`.
  - `docs/howto/generate.md`: a database is required; describe your own database first, managed second. Say that PostgreSQL checks each query and reports its types, not that it decides them or the column names.
  - `docs/howto/managed-databases.md`: no longer "an opt-in feature".
  - `docs/howto/vet.md`: the `pgc/index/leading-column` rule opens no connection, but `vet` needs a database.
  - `docs/howto/ci-cd.md`: the `diff` and `vet` workflows both start PostgreSQL and apply migrations.
  - `CLAUDE.md`, "End-to-End Tests": `base` runs each case with `analyzer.database: false` unless its config has a `database`; `managed-db` covers the default.

## 3. Tests (owner: developer)

Existing cases only.

- [x] 3.1 `internal/endtoend/endtoend_test.go`: add a function that sets `Analyzer.Database` to a pointer to `false` on every `c.SQL[i]` whose `Database` and `Analyzer.Database` are both nil. Use it as the `Mutate` result of the `base` context, and as `MutateConfig` in `BenchmarkReplay`, which ignores errors and would otherwise measure only the failure. `TestExamples` and `TestExamplesVet` need nothing: every example already sets `analyzer.database: false`. Covers "Opted-out cases generate the same code as before". Verify: `go test ./internal/endtoend -run 'TestReplay/base'` passes with no golden changed.

- [x] 3.2 Run the whole `managed-db` context on the code left by 1.6. If any golden outside 3.3 differs, stop and report it. Do not regenerate it.
  - Covers "Existing cases generate the same code", "A query PostgreSQL rejects fails" (`invalid_insert_unknown_column/postgresql/pgx`), "A star that cannot be expanded fails" (`star_expansion_failed/postgresql/pgx`), and all scenarios of "PostgreSQL's types are merged with pgc's own" and "Names and nullability ...": `coalesce_as/postgresql/pganalyze`, `overrides_decimal_package/postgresql`, `coalesce/postgresql/pgx/v5`, `sqlc_embed/postgresql/pgx`, `create_view/postgresql`, `sqlc_narg/postgresql/pgx/v5`.
  - Verify: `go test ./internal/endtoend -run 'TestReplay/managed-db'` passes, and `git status --short internal/endtoend` lists only `endtoend_test.go` and the files of 3.3.

- [x] 3.3 Correct the error positions of three existing cases, which so far pointed into the expanded text. Take the new text from a run with the code from 1.2, and check that only the position changed and that it points at the wrong name in `query.sql`:
  - `invalid_table_alias/postgresql/stderr/managed-db.txt`: `5:3` becomes `4:9`.
  - `invalid_group_by_reference/postgresql/stderr/managed-db.txt`: `4:22` becomes `4:10`.
  - `join_validate_columns/postgresql/pgx/stderr.txt`: `2:65` becomes `2:50`.
  - Covers "An error in a query with a star points at the right place". Verify: `go test ./internal/endtoend -run 'TestReplay/managed-db/(invalid_table_alias|invalid_group_by_reference|join_validate_columns)/'` passes.

## 4. Verification (owner: developer)

Run all of these after 1.6 and 1.7.

- [x] 4.1 `go build ./...`, `go vet ./...` and `go test ./...` pass.
- [x] 4.2 With PostgreSQL running, `go test --tags=examples -timeout 20m ./...` passes, and the output of `go test -v ./internal/endtoend -run TestReplay` shows that `managed-db` cases ran.
- [x] 4.3 With no PostgreSQL available (Docker stopped, `POSTGRESQL_SERVER_URI` unset), `go test ./internal/endtoend -run 'TestReplay/base'` passes.
