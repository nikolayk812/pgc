# Tasks

## 1. Baseline

- [ ] 1.1 Commit the unmodified sqlc copy and OpenSpec setup as the baseline, so the rename is one diff of its own. Verify that `git status` is clean afterwards.
- [ ] 1.2 Record the baseline: run `go build ./...` and `go test ./...` at the root and `go build ./...` in `examples/`, then save the list of failing packages. Verify that the list is written down in this change, as a note under task 1.2.
- [ ] 1.3 Record how often each third-party `github.com/sqlc-dev/<repo>` path appears (`sqlc-testdata`, `pqtype`, `marino`, and the rest). Verify that the counts are saved for the comparison in 3.3.

## 2. Rename

- [ ] 2.1 Apply the bounded regex from design.md to all text files, skipping `.git/`, `openspec/`, `.agents/`, `.claude/` and `docs/reference/changelog.md`. Verify that the `module` lines of all four `go.mod` files read `github.com/nikolayk812/pgc`, `.../examples`, `.../internal/goldeneye` and `.../endtoend`.
- [ ] 2.2 Change the release URL template in `cliff.toml` to `https://github.com/nikolayk812/pgc/releases/tag/{{ version }}`. Verify by reading the file.
- [ ] 2.3 Run `gofmt -w` on every changed `.go` file outside `internal/endtoend/testdata/`. Verify that `gofmt -l` on those files prints nothing.
- [ ] 2.4 Run `go mod tidy` in each of the four modules. Verify that no `require` line changes, apart from the root module's own path in `examples/go.mod`, and that `go.sum` files don't change.

## 3. Verify the rename

- [ ] 3.1 Search for `github.com/sqlc-dev/sqlc` with the spec's boundary, leaving out URLs and the changelog. Verify there are no matches.
- [ ] 3.2 Search for plain `sqlc-dev/sqlc` and review every remaining hit by hand. Verify that each one is an upstream URL, `sqlc-testdata`, `sqlc-gen-greeter`, a `sqlc-dev/sqlc#NNNN` issue reference, or the changelog.
- [ ] 3.3 Count the third-party `sqlc-dev` paths again. Verify that the counts equal the ones from 1.3.
- [ ] 3.4 Check that `Makefile` (`--go_opt`/`--go-grpc_opt`) and `buf.gen.yaml` (`go_package_prefix`) use `github.com/nikolayk812/pgc`. Verify by reading the files.

## 4. Build and test

- [ ] 4.1 Run `go build ./...` and `go vet ./...` at the root. Verify that both succeed.
- [ ] 4.2 Run `go build ./...` in `examples/` and in `internal/goldeneye/`. Verify that both succeed.
- [ ] 4.3 Run `go test ./...` at the root. Verify that the failing packages are no more than the baseline from 1.2.
- [ ] 4.4 Run `go test ./internal/endtoend -run 'TestReplay/base'`. For any case whose golden output differs only in import order, regenerate it with the new binary (`go run ./cmd/sqlc generate` in the case directory), then rerun. Verify that the replay passes, or fails only in cases that need a database.
- [ ] 4.5 List the suites that could not run without databases (`--tags=examples` end-to-end, `examples/` tests, goldeneye checks). Verify that the list is written down in this change, as a note under task 4.5.

## Workflow follow-up

- Review the diff, then commit the rename as its own commit and push to `github.com/nikolayk812/pgc`.
- Archive the change with `/openspec-archive-change` so the `go-module-identity` spec moves into `openspec/specs/`.
- Later changes: rename the `sqlc` binary and CLI, the config file names, and the branding to pgc.
