# Tasks

## 1. Baseline

- [x] 1.1 Commit the unmodified sqlc copy and OpenSpec setup as the baseline, so the rename is one diff of its own. Verify that `git status` is clean afterwards.
- [x] 1.2 Record the baseline: run `go build ./...` and `go test ./...` at the root and `go build ./...` in `examples/`, then save the list of failing packages. Verify that the list is written down in this change, as a note under task 1.2.
  - Note: baseline on the unmodified copy, with Go 1.27.3 and no databases. Root `go build ./...` passes, and so does `go build ./...` in `examples/` and `internal/goldeneye/`. Root `go test ./...` passes with no failing packages: 22 `ok`, 60 with no test files, and `internal/endtoend` takes about 100s. Full output is in `baseline-go-test.txt`.
- [x] 1.3 Record how often each third-party `github.com/sqlc-dev/<repo>` path appears (`sqlc-testdata`, `pqtype`, `marino`, and the rest). Verify that the counts are saved for the comparison in 3.3.
  - Note: counts saved in `thirdparty-sqlc-dev-before.txt` (17 paths, 129 occurrences). Beyond the ones the design names, the list includes `sqlc-gen-go`, `sqlc-gen-kotlin`, `sqlc-gen-python`, `sqlc-gen-test`, `sqlc-gen-typescript`, `sqlc-gen-unsafe-paths` and `plugin-sdk-go`. The regex boundary leaves all of them alone.

## 2. Rename

- [x] 2.1 Apply the bounded regex from design.md to all text files, skipping `.git/`, `openspec/`, `.agents/`, `.claude/` and `docs/reference/changelog.md`. Verify that the `module` lines of all four `go.mod` files read `github.com/nikolayk812/pgc`, `.../examples`, `.../internal/goldeneye` and `.../endtoend`.
- [x] 2.2 Change the release URL template in `cliff.toml` to `https://github.com/nikolayk812/pgc/releases/tag/{{ version }}`. Verify by reading the file.
- [x] 2.3 Run `gofmt -w` on every changed `.go` file outside `internal/endtoend/testdata/`. Verify that `gofmt -l` on those files prints nothing.
- [x] 2.4 Run `go mod tidy` in each of the four modules. Verify that no `require` line changes, apart from the root module's own path in `examples/go.mod`, and that `go.sum` files don't change.

## 3. Verify the rename

- [x] 3.1 Search for `github.com/sqlc-dev/sqlc` with the spec's boundary, leaving out URLs and the changelog. Verify there are no matches.
- [x] 3.2 Search for plain `sqlc-dev/sqlc` and review every remaining hit by hand. Verify that each one is an upstream URL, `sqlc-testdata`, `sqlc-gen-greeter`, a `sqlc-dev/sqlc#NNNN` issue reference, or the changelog.
  - Note: the remaining hits outside the changelog are 153 upstream URLs, 60 third-party `sqlc-testdata`/`sqlc-gen-*` paths, and 1 `sqlc-dev/sqlc#4354` reference (`internal/codegen/golang/result.go`). Everything else is in the exempt `docs/reference/changelog.md`.
- [x] 3.3 Count the third-party `sqlc-dev` paths again. Verify that the counts equal the ones from 1.3.
- [x] 3.4 Check that `Makefile` (`--go_opt`/`--go-grpc_opt`) and `buf.gen.yaml` (`go_package_prefix`) use `github.com/nikolayk812/pgc`. Verify by reading the files.

## 4. Build and test

- [x] 4.1 Run `go build ./...` and `go vet ./...` at the root. Verify that both succeed.
- [x] 4.2 Run `go build ./...` in `examples/` and in `internal/goldeneye/`. Verify that both succeed.
- [x] 4.3 Run `go test ./...` at the root. Verify that the failing packages are no more than the baseline from 1.2.
  - Note: same as the baseline, 22 `ok`, 60 with no test files, 0 failing. Output is in `after-go-test.txt`.
- [x] 4.4 Run `go test ./internal/endtoend -run 'TestReplay/base'`. For any case whose golden output differs only in import order, regenerate it with the new binary (`go run ./cmd/sqlc generate` in the case directory), then rerun. Verify that the replay passes, or fails only in cases that need a database.
  - Note: `TestReplay/base`: 973 pass, 58 skip, 0 fail. No golden needed regenerating, because gofmt found no import-order changes in testdata. The skipped cases are 52 marked `"contexts": ["managed-db"]` (they need a live database), 3 `core`/`base`/`unknown`-context cases, and 3 `process_plugin_*` cases with no `exec.json`. None of the skips come from the rename.
- [x] 4.5 List the suites that could not run without databases (`--tags=examples` end-to-end, `examples/` tests, goldeneye checks). Verify that the list is written down in this change, as a note under task 4.5.
  - Note: not run locally, because there are no databases: `go test --tags=examples ./...` (end-to-end against PostgreSQL/MySQL and others), `TestReplay/managed-db`, `cd examples && go test --tags=examples ./...`, and the `internal/goldeneye` dialect checks. They build, but haven't been executed. CI (`.github/workflows/ci.yml`) runs the first three on push.

## Workflow follow-up

- Review the diff, then commit the rename as its own commit and push to `github.com/nikolayk812/pgc`.
- Archive the change with `/openspec-archive-change` so the `go-module-identity` spec moves into `openspec/specs/`.
- Later changes: rename the `sqlc` binary and CLI, the config file names, and the branding to pgc.
