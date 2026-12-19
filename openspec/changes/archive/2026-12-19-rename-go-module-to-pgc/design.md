# Design

## Context

The repository is an unmodified copy of sqlc at upstream commit `2f30206`. The string `github.com/sqlc-dev/sqlc` appears about 870 times in about 430 files. The matches fall into three kinds that need different handling:

1. **The module itself**: `module` lines, Go imports, `replace`/`require` lines, `protoc`/`buf` options, `output_models_import`, `//go:generate go run`, and `go install` commands. These are renamed.
2. **Other sqlc-dev modules whose names start with `sqlc`**: `github.com/sqlc-dev/sqlc-testdata` and `github.com/sqlc-dev/sqlc-gen-greeter`. A naive substring replace would corrupt them.
3. **URLs to upstream history**: `https://github.com/sqlc-dev/sqlc/issues/...`, `/pull/...`, `/releases/...`, `/tree|blob/main/...`. There are about 150, in comments, testdata `issue.md` files and docs. These stay.

There are four modules: the root, `examples` (which uses `replace github.com/sqlc-dev/sqlc => ../`), `internal/goldeneye`, and `internal/endtoend/testdata`.

## Goals / Non-Goals

**Goals:**
- One mechanical, repeatable rename that touches only references of kind 1.
- The repo builds and its database-free tests pass afterwards.

**Non-Goals:**
- Changing the binary or product name, or anything else the proposal lists as out of scope.
- Making database-backed end-to-end or example tests pass locally. They need running databases and are checked as far as the environment allows.

## Decisions

### Rename with one bounded regex, not a plain substring replace
Use Perl in-place substitution over text files (`grep -rIl` to list them, `perl -pi` to edit):

```
s{(?<!://)github\.com/sqlc-dev/sqlc(?=[/"'`@\s)\]]|$)}{github.com/nikolayk812/pgc}g
```

- The lookahead stops a match on `sqlc-testdata` and `sqlc-gen-greeter`, which continue with `-`.
- The lookbehind `(?<!://)` skips URLs, so upstream issue, PR and release links keep their targets.
- Excluded paths: `.git/`, `openspec/`, `.agents/`, `.claude/`, and `docs/reference/changelog.md`, the upstream release history, whose `go install ...@v1.20.0` lines describe past sqlc releases.

Alternatives considered:
- `go mod edit -module` plus `gofmt -r`: these only cover `go.mod` and Go imports. They miss the Makefile, `buf.gen.yaml`, JSON config, docs and comments, so a regex pass would be needed anyway.
- Rewriting the URLs as well: rejected, because pgc has none of those issues or releases and the links would break.

### Hand-edit the one URL that describes pgc's own future
`cliff.toml` builds release links for releases that pgc will cut, so its template URL changes to `https://github.com/nikolayk812/pgc/releases/tag/...` by hand. Its `://` means the regex skips it.

### Re-sort imports with gofmt, then let the end-to-end goldens decide
gofmt sorts the imports inside each group, and `github.com/nikolayk812/...` sorts earlier than `github.com/sqlc-dev/...`. So some import blocks will be out of order after the rename.
- Non-testdata Go files: run `gofmt -w` on every changed `.go` file outside `internal/endtoend/testdata/`.
- Golden output under `internal/endtoend/testdata/`: the code generator formats its output with `go/format`, which also sorts imports, so gofmt'd goldens should match what the generator produces. Verify with the database-free end-to-end replay (`go test ./internal/endtoend -run 'TestReplay/base'`). For any case that still differs, regenerate that case's output with the newly built binary, not by hand.

### Protobuf output
`internal/remote` and the `buf`-generated packages hold committed `.pb.go` files whose imports the regex already rewrites. Do not regenerate the protobufs as part of this change: `buf`/`protoc` may not be installed, and the regex result is equivalent. The spec's protobuf scenario is checked by reading the updated options in `Makefile` and `buf.gen.yaml`.

## Risks / Trade-offs

- [A reference uses a form the regex does not match, such as a module path followed by `,` or `;`] → After the rename, search again for `sqlc-dev/sqlc` with no boundary and review every remaining hit by hand. Each should be a URL, `sqlc-testdata`, `sqlc-gen-greeter`, `sqlc-dev/sqlc#NNNN`, or the changelog.
- [Accidentally editing a binary file] → `grep -I` skips binaries. Afterwards, `git diff --stat` against the copy shows only text files.
- [Local Go is 1.27.3, but CLAUDE.md asks for 1.27.5+] → `go.mod` declares `go 1.27.0`, so 1.27.3 builds it. If the toolchain asks for a newer version, let `GOTOOLCHAIN=auto` fetch it.
- [Database-backed tests can't run locally] → Record which suites were skipped, rather than claiming they pass.

## Migration Plan

Nothing is deployed or used yet. To roll back, `git checkout -- .` on the uncommitted rename. Once it's committed, revert the commit.
