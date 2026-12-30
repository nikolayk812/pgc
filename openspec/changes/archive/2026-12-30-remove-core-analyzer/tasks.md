# Tasks

File ownership, so that groups can run in parallel:

- `developer` (groups 1, 2, 3, 4 and 6): `internal/cmd/`, `internal/compiler/`, `internal/core/`, `internal/engine/`, `internal/sql/`, `internal/opts/experiment.go`, `internal/cache/`, `internal/plugin/`, `internal/goldeneye/`, `protos/`, `go.mod`, `docs/`, `CLAUDE.md`
- `test-writer` (group 5): `internal/endtoend/`, `internal/opts/experiment_test.go`

Rules for every task: delete only, move no file, rename no package, change no golden except where a task says so. `internal/engine/postgresql/analyzer` imports `internal/analysis` under the alias `core`. That is the database-backed analyzer, unrelated to this change. Leave it.

## 1. Remove the `analyze` command (owner: developer)

- [x] 1.1 Delete `internal/cmd/analyze.go` and the line `rootCmd.AddCommand(newAnalyzeCmd())` in `internal/cmd/cmd.go`. Everything declared in `analyze.go` is used only there, including `formatParseError`. Add no replacement and no custom error. Covers "Running analyze fails as an unknown command". No end-to-end case is possible, because `TestReplay` rejects a command it does not know. Verify with a built binary (`go build -o <scratch>/sqlc ./cmd/sqlc`): `sqlc analyze --dialect postgresql --schema schema.sql query.sql` exits 1, prints nothing to stdout, and prints exactly this to stderr:

  ```
  Error: unknown command "analyze" for "sqlc"
  Run 'sqlc --help' for usage.
  ```

## 2. Remove the core analyzer (owner: developer)

- [x] 2.1 `internal/engine/postgresql` and `internal/core/seed`: keep only what the default catalog reads.
  - `seed.go` in the engine: delete `Dialect()` and the `internal/core` import. Rewrite the comment on `dialectFS`: it embeds the functions and relations goldeneye generates. Fix the comment in `catalog.go` that mentions the analysis core.
  - `internal/core/seed/seed.go`: keep `FunctionsFile`, `RelationsFile`, `Function`, `Arg`, `Relation`, `Column`, `stream`, `Functions`, `Relations`, `argModes` and `argMode`. Delete everything else, including `Settings`, `Type`, `Operator`, `Cast`, `Dialect`, `ExtensionDir`, `ArgMode`, `builder` and its methods. Rewrite the package comment. Delete `extension.go`.
  - In `Relations`, replace `core.ParseTypeExpr(col.Type)` with `col.Type` itself, and drop the `t.Args` length branch. This is safe: no type in `relations.jsonl` has arguments, brackets or upper-case letters, and lengths are in their own field.
  - Verify: `go list -f '{{join .Imports "\n"}}' ./internal/core/seed` lists no `internal/core`, and `TestReplay/base/codegen_json`, whose golden holds the whole system catalog, passes unmodified.

- [x] 2.2 `internal/sql`, `internal/compiler` and `internal/cmd`: remove the core path.
  - `internal/sql/catalog/table.go`: delete `Column.TypeExpr` and the import. `internal/sql/ast/type_name.go`: delete `Canonical`; no parser sets it and it is `omitempty`, so `sqlc parse` output does not change. Keep `Spelling` and `ColumnDef.IsHidden`, because `sqlc parse` always prints them. Only reword the `IsHidden` comment.
  - Delete `internal/compiler/catalog_core.go`, `parse_core.go` and `expand_core.go`.
  - `internal/compiler/engine.go`: delete `coreCatalog`, `coreAnalysis`, `coreDialect`, `newParser`, `Option`, `WithCoreAnalysis`, `initCore`, the `options` parameter of `NewCompiler`, the `switch` over ClickHouse, GoogleSQL, MSSQL and DuckDB, and the `coreCatalog` part of `Close`. Set `c.parser = postgresql.NewParser()` directly. The removed engines still reach `default` and print `unknown engine: <name>`.
  - `internal/compiler/compile.go`: delete `parseCatalogCore`, the `coreAnalysis` branch in `parseCatalog`, and the concurrent half of `analyzeStatements` with its `errgroup` and `runtime` imports. Keep `parseCatalogLegacy` and `analyzeStatements` under their names, and fix their comments.
  - `internal/compiler/parse.go`: delete the `c.coreCatalog != nil` branch. `internal/compiler/query.go`: delete `Column.TypeExpr` and `Parameter.Name`; only core code sets them.
  - `internal/cmd/generate.go`: delete the `copts` block in `parse`. `internal/cmd/shim.go`: delete `pluginTypeExpr`, `pluginTypeArg`, both `TypeExpr` assignments and `Name: p.Name` in `pluginQueryParam`.
  - `SQLCDEBUG=dumpcatalog=1` stops printing an always-nil `TypeExpr` line. This is accepted, since its docs say the output may change.
  - Keep `Query.RawStmt`: `vet` still reads it.
  - Verify: `go build ./...` and `go vet ./...` pass.

- [x] 2.3 Delete everything in `internal/core/` except `seed/`: all `*.go` files (`typeexpr.go` included, since `analyze` and the core were its last users), `analyzer/`, `schema/`, `catalogdb/`, `catalogdef/`, `sqlc.json` and `types.md`. Verify: `go build ./...` passes, and `go list ./internal/core/...` lists only `internal/core/seed`.

- [x] 2.4 `internal/opts/experiment.go`: delete the `CoreAnalyzer` field, its `case` in `isKnownExperiment` and `setExperiment`, its block in `Enabled`, and its line in the package comment. Keep the rest, including `opts.Parser.Experiment` and where `internal/cmd` fills it, so that `SQLCEXPERIMENT` is still read with no experiments defined. Verify: `SQLCEXPERIMENT=coreanalyzer go run ./cmd/sqlc generate` in a scratch copy of `experiment_coreanalyzer/postgresql/stdlib/` writes the committed files and prints nothing.

- [x] 2.5 `internal/cache/cas.go`: delete `CAS.Filename`, which only the core catalog used. Keep everything else in the package; the database-backed analyzer uses it. Verify: `go build ./...` passes.

- [x] 2.6 Run `go mod tidy` at the root. `github.com/ncruces/go-sqlite3`, `go-sqlite3-wasm` and `julianday` must disappear from `go.mod` and `go.sum`, and no other direct dependency may change. The core package also registered the `sqlite3` driver that `internal/cmd/vet.go` names. That branch cannot be reached, because `vet` rejects the `sqlite` engine first, so leave it. Verify: `grep -rn ncruces --include=go.mod --include=go.sum .` finds nothing, and `go build ./...` passes in `examples/`, `internal/endtoend/testdata/` and `internal/goldeneye/`.

- [x] 2.7 `protos/plugin/codegen.proto` and `internal/plugin/codegen.pb.go`: change only the comment on `TypeExpr`. It must say that sqlc never sets the message and keeps it so that `gen.json` output does not change. Keep every message and field. Use `make proto` if `buf` is installed, otherwise edit both comments the same way. Verify: `git diff` shows comment lines only.

- [x] 2.8 Delete `internal/sql/astutils/rewrite.go` and `internal/engine/postgresql/rewrite_test.go`. The deleted `parse_core.go` was the only production caller of `Apply` and `Cursor`, and `TestApply` in that test file is their only remaining user. The nested modules do not import the package.
  - Keep `join.go`, `search.go` and `walk.go`. Also keep the `internal/sql/ast` node types and methods that only `rewrite.go` still reached: they belong to surviving code and are not cleaned up here.
  - `internal/sql/astutils/CLAUDE.md`: remove the "Apply (Rewrite)", "In rewrite.go" and "Rewriting Nodes In Place" parts, and every instruction to update `rewrite.go`. Keep the note that sqlc syntax is handled by `internal/sql/preprocess`. `internal/sql/ast/CLAUDE.md`: remove step 3, "Add to `astutils/rewrite.go`", and renumber the next step.
  - Verify: `grep -rnE 'astutils\.(Apply|Cursor)|rewrite\.go' --include='*.go' --include=CLAUDE.md .` finds nothing. `go build ./...`, `go vet ./...` and `go test ./...` pass at the root, and `go build ./...` passes in `internal/goldeneye/`, `examples/` and `internal/endtoend/testdata/`.

## 3. Dialect data and goldeneye (owner: developer)

- [x] 3.1 In one step, delete the data only the core analyzer read and stop generating it.
  - Delete `types.jsonl`, `operators.jsonl` and `dialect.json` in `internal/engine/postgresql/dialect/`, and the 13 `extensions/*/types.jsonl`. Keep every `functions.jsonl` and `relations.jsonl` unmodified.
  - `internal/goldeneye/postgresql/postgresql.go`: delete `extensionTypes`, `readExtensionTypes` and their use in `Generate`. An extension is skipped when it has no functions; every committed extension has some. Fix the package comment and the one on `encodeFunctions`.
  - `internal/goldeneye/dialect/dialect.go`: delete `SettingsFile`, `TypesFile`, `OperatorsFile`, `CastsFile`, `Type`, `Operator`, `Cast` and `ReadTypes`. Fix the comments that name them.
  - Verify: `go build ./... && go vet ./...` in `internal/goldeneye/`. With a PostgreSQL 16 server that has the contrib extensions, run `POSTGRESQL_SERVER_URI=... go test ./...` there. The result of `TestDialect` depends on the minor version and on the server's locale: it passes on 16.10 with the C locale, and fails on 16.10 with `en_US.utf8` and on 16.16 with either. These failures are older than this change and are not fixed here, so the result must be the same as on the unmodified commit. If no such server is available, report that it was not run.

- [x] 3.2 Remove goldeneye's check of `analyze` cases. It is wired to no engine (`analyze` is `nil` for PostgreSQL). Delete `internal/goldeneye/endtoend/` and `internal/goldeneye/analysis/`. In `internal/goldeneye/cmd/goldeneye/main.go`, delete `checkAnalyzeCases`, the `cases` and `analyze` fields and the text about analyze cases; `check` returns `nil` after its "ok" line. Leave the unused `install` code for other engines. Verify: `go build ./... && go vet ./...` in `internal/goldeneye/`.

The `gen` workflow, the goldeneye targets in `Makefile` and its entry in `.github/dependabot.yml` stay as they are.

## 4. Docs (owner: developer)

- [x] 4.1 Remove the `analyze` command from the docs: delete `docs/howto/analyze.md`, its line in `docs/toc.yaml` and the `analyze` line in `docs/reference/cli.md`. No other page links to it. Leave the mentions of PostgreSQL's `EXPLAIN (ANALYZE ...)` and of the `analyzer` config option. Verify: `go test ./internal/docs` passes (it checks that `toc.yaml` and the pages match), and `grep -rn 'howto/analyze\|sqlc analyze' docs` finds nothing once 4.2 is done.

- [x] 4.2 `docs/reference/environment-variables.md`: delete the `### coreanalyzer` section, and replace "The following experiments are defined:" with "No experiments are currently defined. Unknown names are ignored." Verify: `grep -rn coreanalyzer docs` finds nothing.

- [x] 4.3 `CLAUDE.md`: remove what no longer exists.
  - "Testing Strategy": drop "the analysis core" from the list of things a change can touch.
  - "End-to-End Tests": use `{"command": "parse", "args": [...]}` as the example of a non-`generate` case, and say that stdout is compared with `stdout.txt`; `stdout.json` goes in 5.1.
  - "End-to-End Tests": also drop "and the experiments it is generated under", and the paragraphs and command about the `core` context.
  - "Dialect Checks": drop the check of `analyze_*` cases and `fixture.sql` (no such file exists).
  - "Key Directories": `dialect/` holds the built-in functions and system tables; `goldeneye` no longer checks analyze cases; `/internal/core/` holds the reader of those lists.
  - Verify: `grep -niE 'coreanalyzer|SQLC_TEST_CORE|analysis core|fixture.sql|stdout.json|analyze' CLAUDE.md` finds nothing.

## 5. Tests (owner: test-writer)

- [x] 5.1 The harness in `internal/endtoend/`. Covers "Nothing of the core analyzer is left".
  - `endtoend_test.go`: delete the `core` context, the `Experiments` field of `textContext` and the code that joins it. Keep `opts.ExperimentFromString(args.Env["SQLCEXPERIMENT"])`. No other case names the `core` context, and no `stderr/core.txt` exists.
  - `endtoend_test.go`: change `case "parse", "analyze", "fmt":` to `case "parse", "fmt":`.
  - `case_test.go`: make `parseStdout` read only `stdout.txt`, since only `analyze` cases had a `stdout.json`. Keep the discovery of cases without a config; `parse_basic` needs it.
  - Drop `analyze` from the comments on config-less cases in `case_test.go`, `ddl_test.go` and `fmt_test.go`.
  - Verify: `go vet ./internal/endtoend` passes, `grep -rnwE 'SQLC_TEST_CORE|analyze' internal/endtoend/*.go` finds nothing, and `go test ./internal/endtoend -run 'TestReplay/base/(parse_basic|fmt)'` passes.

- [x] 5.2 `internal/opts/experiment_test.go`: delete the rows that name `coreanalyzer` in `TestExperimentFromString`, `TestExperimentEnabled` and `TestIsKnownExperiment`. Add none: the existing "unknown experiment" rows cover the behaviour. Verify after 2.4: `go test ./internal/opts`.

- [x] 5.3 Delete `internal/endtoend/testdata/star_expansion_core/`. Its golden needs the core analyzer: the default one gives `StarExpansionCTE` its own row type instead of `Bar`. The other `star_expansion*` cases cover the default analyzer. Verify: `go build ./...` in `internal/endtoend/testdata/`.

- [x] 5.4 Keep `internal/endtoend/testdata/experiment_coreanalyzer/postgresql/stdlib/` with every file unmodified. Covers "A leftover coreanalyzer setting changes nothing". It was checked that the default analyzer writes the same files in the `base` context. In `managed-db` the case will now use the database for the first time. If only that context differs, add `"contexts": ["base"]` to its `exec.json` and report it. Verify after 2.4: `go test ./internal/endtoend -run 'TestReplay/(base|managed-db)/experiment_coreanalyzer'`.

- [x] 5.5 Leave `internal/endtoend/testdata/codegen_json/` unmodified. Covers "JSON output is byte-identical". Verify after group 2: `go test ./internal/endtoend -run 'TestReplay/base/codegen_json'`.

- [x] 5.6 Delete the eight case directories `internal/endtoend/testdata/analyze_{ast,basic,dml,extension,params,select,system_catalog,types}/`. They test only the removed command. Verify: `ls -d internal/endtoend/testdata/analyze_*` finds nothing, and `find internal/endtoend/testdata -name stdout.json` finds nothing.

## 6. Verification (owner: developer)

- [x] 6.1 Run `gofmt -l` on the changed files, then `go build ./...`, `go vet ./...` and `go test ./...` at the root, and `go build ./...` in `examples/`, `internal/goldeneye/` and `internal/endtoend/testdata/`. All pass, with no failure that is not also on the unmodified commit.

- [x] 6.2 With PostgreSQL running, run `go test --tags=examples -timeout 20m ./...`. `TestReplay/base` and `TestReplay/managed-db` pass. Covers "Existing cases generate the same code".

- [x] 6.3 `git status` shows no modified file under `internal/endtoend/testdata/`, apart from deletions and a possible `exec.json` edit from 5.4. `git diff -M --name-status` shows no renames.

- [x] 6.4 `grep -rnE 'coreanalyzer|WithCoreAnalysis|SQLC_TEST_CORE|analysis core' --exclude-dir=openspec --exclude-dir=.git .` finds only the `experiment_coreanalyzer` case. `grep -rn 'sqlc analyze' --exclude-dir=openspec --exclude-dir=.git .` finds nothing.

## Workflow follow-up

- Done, with the user's approval: `openspec/config.yaml` no longer names the `core` context in the `tasks` rule on `TestReplay`, nor `analyze` in the `specs` rule on scenarios.
