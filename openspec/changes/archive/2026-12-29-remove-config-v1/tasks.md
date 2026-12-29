# Tasks

Groups 1, 2 and 4 are for `developer`, groups 3 and 5 for `test-writer`, and group 6 is the final check. "D<n>" is a decision in design.md.

The two owners never edit the same file:
- `developer`: `internal/config/` except `config_test.go`, `internal/cmd/`, `docs/`, `openspec/config.yaml`
- `test-writer`: `internal/endtoend/`, `internal/config/config_test.go`, `examples/`

Both can start at once. Version 2 already works, so group 3 passes before or after group 1. In a shared working tree, end-to-end runs fail between the end of 1.1 and the end of group 3, so `developer` does not run them before group 6. Order within each owner: 1, 2, 4 and 3, 5.

Do not commit. Leave `openspec/changes/archive/` and `docs/reference/changelog.md` alone.

## 1. Remove version 1 (`developer`)

- [x] 1.1 Delete `internal/config/v_one.go` and `internal/config/v_one.json`. In `internal/config/config.go`, remove `case "1"` from the `switch` in `ParseConfig`. In `internal/cmd/cmd.go`, remove the `v1` flag, the `MarkFlagsMutuallyExclusive("v1", "v2")` call and the `useV1` code in `initCmd`, and make `yamlConfig` a plain `config.Config{Version: "2"}`. Keep the `v2` flag as it is (D2). Verify: `go build ./...` passes, and in an empty directory outside the repository `sqlc init --v1` prints `Error: unknown flag: --v1` and writes nothing.
- [x] 1.2 In `internal/cmd/generate.go`, change `errMessageNoVersion` to say `Set the version to 2` and show `"version": "2"`, and change `errMessageUnknownVersion` to the text in D1. Neither message has a link or a migration hint. Verify: `sqlc generate` prints exactly the stderr of the scenarios "A version 1 config is rejected" and "A config without a version" in `specs/config-version/spec.md`.

## 2. Documentation (`developer`)

- [x] 2.1 In `docs/reference/config.md`, delete everything from `## Version 1` to the end of the file, and say in the introduction that `version` must be `"2"`. Add no migration section, table or hint (D1). Verify: `grep -niE "version 1|migrat" docs/reference/config.md` shows nothing about config version 1.
- [x] 2.2 Remove version 1 from the other pages: the `#### Version 1 configuration` section at the end of `docs/howto/overrides.md`; the `version: '1'` block in `docs/howto/rename.md`, adding `gen.go` with `package: db` and `out: db` to the version 2 block after it, which is now the only config for that step and generates nothing without it; and in `docs/reference/datatypes.md`, convert the `go-geom` JSON config to version 2 by D5. Verify: `grep -rnE "version['\"]?: *['\"]?1(['\"]|\$)|version-1-configuration|migrating-from-version-1" docs` finds nothing.
- [x] 2.3 In `openspec/config.yaml`, change the `tasks` rule that reads `both JSON schemas (internal/config/v_one.json, v_two.json)` to `the JSON schema (internal/config/v_two.json)`. The file has uncommitted edits by the user: change only this phrase. Verify: compared with `git diff openspec/config.yaml` taken before the edit, only this line differs.

## 3. Tests: convert the version 1 configs (`test-writer`)

All cases are PostgreSQL. This group touches 270 configs with one rule, so it is grouped by kind instead of one task per directory.

- [x] 3.1 List the version 1 configs: `sqlc.json`, `sqlc.yaml` and `sqlc.yml` files under `internal/endtoend/testdata/` and `examples/` whose `version` is `1`, quoted or not. Delete the directory `internal/endtoend/testdata/deprecated_go_options_v1` (D4). Verify: the list has 270 entries before the deletion, 266 of them under `testdata`.
- [x] 3.2 Convert the remaining 269 files by D5, using a throwaway script outside the repository for the 267 JSON files. Convert `order_by_non_existing_column/postgresql/sqlc.yaml` and `yaml_overrides/sqlc.yaml` by hand. 12 configs have no `engine` and 10 have no `name`, so apply the defaults in D5. Covers "Converted cases keep their goldens", "Top-level rename and overrides keep working", "Converted examples keep their code" and "No version 1 configs remain". Verify: repeating the search of 3.1 finds nothing.
- [x] 3.3 Run `go test ./internal/endtoend -run 'TestReplay/base|TestFormat|TestExamples$'`. Verify: it passes, and `git status --porcelain internal/endtoend/testdata examples` lists only modified `sqlc.json`/`sqlc.yaml` files (269) and the deleted files of `deprecated_go_options_v1`. If a golden differs, fix the config, never the golden.

## 4. Code cleanup (`developer`, after group 1)

- [x] 4.1 Keep the cleanup in `internal/config` to deletions (D6): no code is moved or merged, `ParseConfig` keeps its `switch` with `case "2"` and `default`, and `v_two.go` stays as it is. Verify: `git diff HEAD --stat -- internal/config/v_two.go` prints nothing, `git diff HEAD -- internal/config/config.go` shows only the removed `case "1"` branch, and `go build ./...` and `go vet ./internal/config ./internal/cmd` pass.
- [x] 4.2 Check that nothing else was left behind. Verify: `git grep -nE "V1GenerateSettings|v1PackageSettings|v1ParseConfig|v_one|useV1" -- ':!openspec'` finds only what group 5 removes, and no import, constant or error in `internal/config` or `internal/cmd` lost its last user through this change. Leave everything listed under Non-Goals in design.md.

## 5. Test cleanup (`test-writer`, after group 3)

- [x] 5.1 In `internal/endtoend/json_schema_test.go`, delete the `schemaOne` line and the `case "1"` branch, because `v_one.json` is gone. `schemaTwo` keeps its name, and the `switch` keeps `case "2"` and `default` (D6). Verify: `git diff HEAD` on the file shows only those deleted lines, and `go test ./internal/endtoend -run TestJsonSchema` passes.
- [x] 5.2 In `internal/config/config_test.go`, make only these edits: `missingPackages` and `unknownFields` to version `2`, the expected type in the "unknown fields" row to `config.Config`, and `unknownVersion` from `foo` to `1` (D3). `validConfigOne`, its content and `FuzzConfig` stay as they are. Add no new row. Verify: `git diff HEAD` on the file shows four changed lines, and `go test ./internal/config` passes once 1.1 is done.

## 6. Verification (after groups 1 to 5)

- [x] 6.1 `go build ./...`, `go vet ./...` and `go test ./...` pass at the root, `go build ./...` passes in `internal/endtoend/testdata/`, and `go vet --tags=examples ./...` passes in `examples/`.
- [x] 6.2 `go test ./internal/endtoend -run 'TestReplay/base'` passes, including `rename/v1/pgx/v5`, `rename/v2/pgx/v5`, `overrides_nullable/postgresql/pgx/v5`, `yaml_overrides` and `deprecated_go_options_v2`. `SQLC_TEST_CORE=1 go test ./internal/endtoend -run 'TestReplay/core'` fails for the same cases as a clean checkout of `HEAD` (103 when this was planned).
- [x] 6.3 With a database (`POSTGRESQL_SERVER_URI` or Docker), `go test -count=1 ./internal/endtoend -run 'TestReplay/managed-db'` and `go test -count=1 --tags=examples ./internal/endtoend -run 'TestValidSchema|TestExamplesVet'` pass. If no database is available, say so here.
- [x] 6.4 By hand, with a binary built from the tree and in directories outside the repository, check every scenario under the first three requirements of `specs/config-version/spec.md` and both scenarios of "The cloud config block is rejected" in `specs/cloud-independence/spec.md`. Also run `sqlc vet` on the version 1 config: it prints the same text followed by `invalid version number`.
- [x] 6.5 `git status --porcelain` shows no change under `openspec/changes/archive/` and no modified `.go`, `.sql` or `stderr` file under `internal/endtoend/testdata/` or `examples/`, apart from the deleted `deprecated_go_options_v1`. `openspec validate remove-config-v1 --strict` passes.
