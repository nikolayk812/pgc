# Proposal

## Why

pgc reads two configuration formats inherited from sqlc. Version 1 is a second set of Go structs, a second JSON schema, a translation layer and a second docs section, and every config option has to be added to both. The user wants only version 2.

## What Changes

- **BREAKING** A `version: "1"` config file is rejected by every command that reads a config (`generate`, `compile`, `diff`, `vet`, `createdb`, `fmt`). It fails with the existing invalid-version error, whose text now names only version 2. Nothing is generated. pgc does not convert the file.
- **BREAKING** `sqlc init --v1` is removed and fails with `Error: unknown flag: --v1`. `sqlc init` and `sqlc init --v2` write the same version 2 file as before.
- The error for a config without a version tells the user to set version 2, instead of "1 or 2".
- The version 1 reference in `docs/reference/config.md` is deleted, and the introduction of that page says that `version` must be `"2"`. The version 1 snippets in the other pages are removed or converted.
- The 265 end-to-end cases and 4 examples that use a version 1 config are converted to version 2. `deprecated_go_options_v1` is deleted, because `deprecated_go_options_v2` covers the same options.
- Code that the removal leaves dead is deleted: the version 1 branch of the version check, and the lines that load and use the version 1 schema in `TestJsonSchema`. No code is moved, merged or renamed, and `internal/config/v_two.go` is not touched.

**Generated code does not change.** The converted cases and examples keep their committed output byte for byte, and a version 2 file behaves as before.

### Out of scope

- Any help with moving from version 1: a migration guide, a hint in the error messages, an automatic converter, or a deprecation period (user decision, design.md D1).
- Any change to the version 2 format, its defaults or its other error messages.
- Renaming test case directories, and removing the dead code left from other engines (design.md, Non-Goals).

## Capabilities

### New Capabilities
- `config-version`: which configuration file versions pgc accepts, what it prints for the others, and which version `init` writes.

### Modified Capabilities
- `cloud-independence`: a version 1 config with a `cloud` key now fails on its version, not on the key.
- `go-driver-support`: no requirement mentions version 1 packages or the `deprecated_go_options_v1` case any more. The requirement that the deprecated options are accepted is replaced by an equivalent one for `gen.go`. Behaviour does not change.

## Impact

- **Code**: `internal/config` (`v_one.go` and `v_one.json` deleted, one branch removed from `config.go`), `internal/cmd/cmd.go`, `internal/cmd/generate.go`.
- **Tests**: 265 configs under `internal/endtoend/testdata/`, `internal/endtoend/json_schema_test.go`, `internal/config/config_test.go`.
- **Examples**: `examples/{batch,booktest,jets,ondeck}/sqlc.json`.
- **Docs**: `docs/reference/config.md`, `docs/reference/datatypes.md`, `docs/howto/overrides.md`, `docs/howto/rename.md`.
- **Project config**: the task rule in `openspec/config.yaml` that names `v_one.json`.
- **Dependencies**: none change.
- **Users**: a version 1 file no longer works. It has to be rewritten as version 2.
