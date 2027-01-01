# Tasks

Rules for every task: only delete `sqlc.slice` code, and in 1.8 the dead engine code. Do not move, rename or simplify anything else, and do not add test cases or Go tests. Do not commit. The working tree may hold changes of `remove-in-memory-analysis`; leave them alone.

Groups 1, 2 and 3 can be done in parallel. The end-to-end tests need PostgreSQL 18.

A trial run in a copy of the repository produced every result quoted below. If you get something else, stop and report.

## 1. Remove the code (owner: developer)

Tasks 1.1 to 1.4 only build together, so build after 1.4.

- [x] 1.1 `internal/sql/preprocess/scan.go`, `sqlcCall`: delete `case "slice":` and its body. The `default` branch then returns `sqlerr.FunctionNotFound("sqlc.slice")`, which is the wanted error. Verify: 1.4.

- [x] 1.2 `internal/sql/preprocess/preprocess.go`. Verify: `grep -ni slice internal/sql/preprocess/*.go` finds nothing after 1.5.
  - Delete the `Statement.Slices` field with its comment, the `kindSlice` constant, `case kindSlice:` in `Dialected` and in `param`, and the function `sliceMarkerLen`.
  - In `Dialected`, `stmt.Numbers[newStart+sliceMarkerLen(d, occ)]` becomes `stmt.Numbers[newStart]`.
  - In `Dialect.replacement`, delete both `if occ.kind == kindSlice` blocks and the comment about slices under `StyleDollar`.
  - Remove `sqlc.slice(), ` from the package comment.
  - Leave the switch in `Dialected` that now has one case. The dialects of other engines go in 1.8.

- [x] 1.3 `internal/sql/named/param.go`: delete the `isSqlcSlice` field, `NewSqlcSlice`, `IsSqlcSlice` and the `isSqlcSlice` line in `mergeParam`. Verify: 1.4.

- [x] 1.4 Delete the mark everywhere it is passed on. Verify: `go build ./...` passes, `gofmt -l internal` lists none of these files, and `grep -rn SqlcSlice internal --include='*.go'` finds only `.pb.go` files.
  - `internal/compiler/resolve.go`: the seven `IsSqlcSlice: p.IsSqlcSlice(),` lines.
  - `internal/compiler/query.go`: the field `Column.IsSqlcSlice` and the blank line after it.
  - `internal/compiler/analyze.go`, `convertColumn`: the `IsSqlcSlice` line.
  - `internal/cmd/shim.go`, `pluginQueryColumn`: the `IsSqlcSlice` line. The plugin field is then always `false`.
  - `internal/codegen/golang/go_type.go`, `goValueType`: both `if col.IsSqlcSlice` blocks.

- [x] 1.5 Existing preprocessor test in `internal/sql/preprocess/`. Verify: `go test ./internal/sql/...` passes, and no other fixture under `testdata/postgresql` changed.
  - `preprocess_test.go`: delete the `Slice` field of `parameter`, the `isSlice` line and the `Slice: isSlice` line.
  - Delete `testdata/postgresql/slice_is_an_array` and `testdata/postgresql/slice_string_constant`. The MySQL and SQLite fixtures go in 1.8.

- [x] 1.6 Internal analysis format: delete `bool is_sqlc_slice = 17;` from `protos/analysis/analysis.proto` and regenerate `internal/analysis/analysis.pb.go` and `analysis_vtproto.pb.go`.
  - Do not run `make proto`. It sends the files to a remote service, rewrites unrelated files and does not produce the `vtproto` file.
  - Run this from the repository root instead. It writes nothing else into the repository:
    ```bash
    T=$(mktemp -d)
    GOBIN=$T go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.30.0
    GOBIN=$T go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@v0.4.0
    GOBIN=$T go install github.com/bufbuild/buf/cmd/buf@v1.34.0
    cat > $T/gen.yaml <<EOF
    version: v1
    managed:
      enabled: true
      go_package_prefix:
        default: "github.com/nikolayk812/pgc/internal"
    plugins:
      - plugin: go
        path: $T/protoc-gen-go
        out: internal
        opt: paths=source_relative
      - plugin: go-vtproto
        path: $T/protoc-gen-go-vtproto
        out: internal
        opt: paths=source_relative
    EOF
    $T/buf generate protos --template $T/gen.yaml --path protos/analysis
    ```
  - The raw bytes at the end of `analysis.pb.go` also change from the old module path to `nikolayk812/pgc`. That is expected.
  - Verify: `git status --short protos internal/analysis internal/plugin internal/vet` lists exactly the three files named above, and `go build ./...` passes.

- [x] 1.7 Keep `is_sqlc_slice = 13` in `protos/plugin/codegen.proto` and all of `internal/plugin/`. Verify: `git diff --stat protos/plugin internal/plugin` is empty.

- [x] 1.8 `internal/sql/preprocess/`: delete the MySQL, SQLite and ClickHouse dialects, the options and branches only they used, and `testdata/mysql` and `testdata/sqlite`. Update the package's `CLAUDE.md`. Behaviour does not change, because the `engine-support` spec already rejects these engines. Verify: `go test ./internal/sql/...` passes, and `testdata/` holds only `postgresql`.

## 2. Tests (owner: test-writer)

All paths are under `internal/endtoend/testdata/`. Verification needs group 1. To regenerate a golden, run sqlc in the case directory with a temporary config that adds `servers` and `database.managed: true`, and do not keep that config.

- [x] 2.1 `sqlc_slice/postgresql/pgx`: now an expected failure. Covers "A query with sqlc.slice fails".
  - Delete the `go/` directory. Leave `query.sql`, `schema.sql` and `sqlc.json` as they are.
  - Add `stderr.txt` from the output of `sqlc generate`:
    ```
    # package querytest
    query.sql:3:14: function "sqlc.slice" does not exist
    query.sql:7:14: function "sqlc.slice" does not exist
    ```
  - Verify: `go test ./internal/endtoend -run 'TestReplay/base/sqlc_slice'` passes.

- [x] 2.2 `query_parameter_limit_to_two/postgresql`: covers "A list is passed with ANY", and still tests `query_parameter_limit: 2`.
  - In `query.sql`, `DeleteAuthors`: replace `id IN (sqlc.slice(ids))` with `id = ANY(sqlc.arg(ids)::bigint[])`. Regenerate.
  - Exactly one generated line changes: `WHERE id IN ($2) AND name = $1` becomes `WHERE id = ANY($2::bigint[]) AND name = $1` in `go/query.sql.go`. The signature `DeleteAuthors(ctx context.Context, name string, ids []int64) error` stays.
  - Verify: `go test ./internal/endtoend -run 'TestReplay/base/query_parameter_limit_to_two'` passes.

- [x] 2.3 `codegen_json`: change nothing. It covers "JSON output is byte-identical". Verify: `go test ./internal/endtoend -run 'TestReplay/base/codegen_json'` passes, and `git diff --stat` does not list the case.

## 3. Docs and comments (owner: developer)

- [x] 3.1 `docs/reference/macros.md`, section `sqlc.slice`: keep the heading, because people coming from sqlc look for it. Replace only its first paragraph with: "`sqlc.slice` is not supported. A query that uses it fails with `function "sqlc.slice" does not exist`." The rest already shows `= ANY(sqlc.arg('ages')::int[])`. Leave `docs/reference/changelog.md`, which is sqlc's history. Verify by reading the section.

- [x] 3.2 `internal/sql/preprocess/CLAUDE.md`: delete the `sqlc.slice(name)` table row and the `Slices` bullet, change "embed and slice spans" to "embed spans", and remove `slice` from the list under "Adding a dialect". `internal/sql/named/CLAUDE.md`: delete the three mentions of `sqlc.slice()`. Verify: `grep -in slice` finds nothing in either file.

- [x] 3.3 `internal/cmd/fmt.go`: in the comment after `formatQueries`, delete the example about `sqlc.slice()`. Keep "Not every query file parses without the compiler's help. Leave those files as they are." Verify: `go build ./internal/cmd`.

- [x] 3.4 `docs/reference/macros.md`, section `sqlc.slice`: add this paragraph after the Go example, before "See [Passing a slice". Change no code.

  ```
  Keep the cast if the column has a type override set with `column`. With the
  cast, the parameter is a slice of the cast's type, such as `[]int32`, and the
  column's override is not used. Without the cast, the parameter gets the
  override's type for a single value and cannot hold a slice.
  ```

  Background: with `authors.id` overridden to `x.AuthorID`, `ANY(sqlc.arg(ids)::bigint[])` gives `ids []int64` and `ANY(sqlc.arg(ids))` gives `ids x.AuthorID`. Both are the same before and after this change; only `sqlc.slice` gave `[]x.AuthorID`. Verify by reading the section.

## 4. Verification (owner: developer)

- [x] 4.1 `go build ./...`, `go vet ./...` and `go test --tags=examples -timeout 20m ./...` pass with PostgreSQL 18, and `go build ./...` passes in `internal/endtoend/testdata/`.

- [x] 4.2 `git diff --stat -- internal/endtoend/testdata examples` lists only the two cases from group 2. `stderr.txt` of `sqlc_slice` is new.

- [x] 4.3 `grep -rniE 'sqlc[._]?slice' . --exclude-dir=.git --exclude-dir=openspec` finds matches only in `protos/plugin/codegen.proto`, `internal/plugin/codegen.pb.go`, `docs/reference/macros.md`, `docs/reference/changelog.md`, `codegen_json/gen/codegen.json` and `sqlc_slice/`.
