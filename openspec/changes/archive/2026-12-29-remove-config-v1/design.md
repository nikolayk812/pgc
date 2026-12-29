# Design

## Context

- `config.ParseConfig` (`internal/config/config.go`) decodes the file twice: first leniently into `versionSetting`, then strictly (`KnownFields(true)`) in `v1ParseConfig` or `v2ParseConfig`. `V1GenerateSettings.Translate` turns version 1 into the same `config.Config` that version 2 decodes to, so nothing after `ParseConfig` knows which version it reads.
- `V1GenerateSettings` has one other user, `sqlc init --v1` (`internal/cmd/cmd.go`). `v_one.json` is read only by `TestJsonSchema`; no schema is embedded in the binary.
- 270 files are version 1: 266 under `internal/endtoend/testdata/` (264 `sqlc.json`, 2 `sqlc.yaml`) and 4 `examples/*/sqlc.json`. Each has exactly one entry in `packages`.
- `TestFormat` and `TestValidSchema` call `config.ParseConfig` on every case and stop on an error, so the harness cannot hold a case whose config fails to parse.

### How version 1 and version 2 differ

| | Version 1 | Version 2 |
|---|---|---|
| Missing `engine` | defaults to `postgresql` | `error parsing sqlc.yaml: unknown engine` |
| Go package name | `name`, default: base of `path` | `gen.go.package`, default: base of `out` |
| `# package <name>` header in errors | always the package name | empty when `gen.go.package` is omitted |
| Go options | on the package | under `gen.go` |
| Global `overrides`, `rename` | top level | `overrides.go.overrides`, `overrides.go.rename` |
| Type in unknown-field errors | `config.V1GenerateSettings`, `config.v1PackageSettings` | `config.Config`, `config.SQL`, `opts.Options` |
| Query set name (`createdb --queryset`) | the package `name` | `sql[].name`; never usable in version 1, which cannot declare `servers` |
| `config.version` in vet rules | `"1"` | `"2"` |

No option exists only in version 1. Version 2 alone has `servers`, `gen.json`, `initialisms`, `wrap_errors`, `inflection_exclude_table_names` and `rename` per query set. All other defaults are the same, including `strict_order_by: true`.

### Evidence

The plan was tried on a copy of the repository on 2026-12-29, without a database:

- Each of the 270 configs, converted by the table in Decision 5, parses to the same `config.Config` as before, except for `Version` and `SQL.Name`. Neither affects `generate` or the analysis, so the `managed-db` context gets the same input too. That context itself was not run.
- With version 1 removed, `TestReplay/base`, `TestFormat`, `TestJsonSchema` and `TestExamples` pass with no golden modified. `TestReplay/base` goes from 321 passes and 48 skips to 320 and 48; the difference is the deleted case.
- `TestReplay/core` has the same 103 failures before and after the removal.

## Goals / Non-Goals

**Goals:**
- One config format and one schema, with as few files changed as possible and no code moved.
- Existing coverage kept, with no golden changed.

**Non-Goals** (tempting, but not caused by version 1):
- The constants and branches for other engines (`EngineMySQL` and the rest, the multi-engine check in `validateGlobalOverrides`, `mysql` and `sqlite` in `v_two.json` and in the docs). That is the separate follow-up already noted in `2026-12-21-go-codegen-pgx-v5-only`.
- `ErrNoQuerierType`, `ErrUnknownEngine` and `Paths.UnmarshalJSON`, which nothing uses today either.
- The deprecated override keys `postgres_type` and `null`. They work in version 2.
- `TestJsonSchema` ignores the validation result and only checks that validation runs. Making it strict could fail on existing configs.
- In `v_two.json`, 16 keys of `gen.go` sit beside `properties` instead of inside it, so the schema does not check them: `rename`, `sql_package`, `sql_driver`, the ten `output_*` keys, `inflection_exclude_table_names`, `query_parameter_limit` and `omit_unused_structs`. This was so before this change. Moving them is a follow-up, best done together with a strict `TestJsonSchema`.
- The missing newline after `No packages are configured`, and the `docs.sqlc.dev` link that `init` prints.

## Decisions

The user asked for the removal and for "code cleanup after config v1 is removed", and delegated the open questions ("let architect design everything"). On review the user settled the migration part of Decision 1, the deletion in Decision 4, and Decision 6. Decisions 2 and 3 are the architect's and can still be overridden.

### 1. A version 1 file fails with the existing invalid-version error, without migration help
`version: "1"` takes the same path as any other unsupported version, `ErrUnknownVersion`. `errMessageUnknownVersion` (`internal/cmd/generate.go`) becomes:

```
The configuration file has an invalid version number.
The supported version can only be "2".
```

`vet` and `createdb` repeat `invalid version number` on a last line, as they do for every config error today.

Settled by the user on review, about the "Migrating from version 1" section that was first written for `docs/reference/config.md`: "I don't need any instructions for migration!" So the docs have no migration section, and neither version error carries a link or a hint. The docs only say, in the introduction of that page, that `version` must be `"2"`. This replaces the earlier draft of this decision, which had a guide and a link to it.
- Rejected: a separate error for version 1 (a new sentinel, message and `switch` case for one extra sentence); a deprecation period (it keeps all the code the user wants gone); converting the file silently (a user could not tell which format is in effect).

### 2. `init --v1` is removed, `--v2` stays
`--v1` fails as an unknown flag. `--v2` stays accepted, because a script that runs `sqlc init --v2` is correct and should not break. It had no effect before either: only `--v1` was read.
- Rejected: removing both (breaks correct scripts for one line of code); keeping `--v1` with its own error (code for a removed feature).

### 3. No end-to-end case for the errors
The new error texts and `init` are checked by hand (task 6.4). The existing "unknown version" row of `TestBadConfigs` changes its input from `foo` to `1`, so the rejection of version 1 stays pinned. The removal does not force this edit, but it is the only automated check of the new behaviour. It is a unit test because the harness cannot hold an unparseable config (Context).
- Rejected: `config_version_*` cases, with a new `exec.json` flag so that `TestFormat` and `TestValidSchema` skip them. In `2026-12-20-remove-plugins-and-cloud` the user dropped exactly that: "don't add new testcases for errors!".

### 4. `deprecated_go_options_v1` is deleted, no directory is renamed
The case existed to show that the two deprecated options work in version 1. Converted, it would repeat `deprecated_go_options_v2`, which checks the same two warnings.

Settled by the user on review, and not reopened: "should I restore deprecated_go_options_v1 with a converted config  - no!!"

`rename/v1` stays and keeps its name. Converted, it covers the global `overrides.go.rename`, while `rename/v2` covers `gen.go.rename`. The name is now slightly wrong, but the user asked earlier not to change the folder structure.

### 5. Conversion rule for the committed configs
This is the rule for the repository's own cases and examples. It is not published for users (Decision 1). For each `packages[]` entry, in this key order:

| Version 1 | Version 2 |
|---|---|
| `engine`, or missing | `sql[].engine`, `postgresql` when missing |
| `schema`, `queries`, `database`, `analyzer`, `rules`, `strict_function_checks`, `strict_order_by` | the same key on `sql[]` |
| `name`, or missing | `sql[].gen.go.package`, the base of `path` when missing |
| `path` | `sql[].gen.go.out` |
| every other key | the same key under `sql[].gen.go`, in its original order |
| top-level `overrides`, `rename` | `overrides.go.overrides`, `overrides.go.rename` |
| top-level `rules` | unchanged (no committed config has it) |

`package` is always written, even where the default would do, because the `# package <name>` header in `stderr` goldens needs it. `sql[].name` is not written. JSON files use 2-space indentation and end with a newline. The two YAML files are converted by hand.

### 6. Cleanup: delete what is dead, move nothing
The cleanup only deletes what the removal left without a use. In `internal/config`, that is `v_one.go`, `v_one.json` and the `case "1"` branch of `ParseConfig`. `v_two.go` stays exactly as it is, and `ParseConfig` keeps its `switch` with `case "2"` and `default`. A version 1 file reaches `default`, which returns `ErrUnknownVersion`.

Settled by the user on review: "don't move code!!" and "I want mininmal number of files changed". This replaces the earlier draft of this decision, which merged `v2ParseConfig` and `validateGlobalOverrides` into `config.go` and deleted `v_two.go`.

Two things look redundant now and stay: the `switch` over a single version, and the version checks that `v2ParseConfig` repeats. They were there before, and they are harmless. The same rule holds for the tests: `json_schema_test.go` loses only its version 1 lines, `config_test.go` changes only the inputs and the message that depend on version 1, and nothing is renamed. `v_two.json` also keeps its name.

### 7. Layers and replay contexts
Only config and commands change. The engine, AST, catalog, analysis core, compiler and codegen are not touched. `base`, `managed-db` and `core` all start from the same parsed `Config`, so no case needs a `"contexts"` restriction.

## Risks / Trade-offs

- [A user upgrades with a version 1 file and generation stops] → Intended. The error names the supported version. The user decided against further help (Decision 1).
- [A file changed to version 2 without an `engine` fails with the unclear `unknown engine`] → Accepted: this is how version 2 already behaves.
- [A conversion mistake silently weakens a case] → Goldens must not change (task 3.3), and the rule in Decision 5 was checked against all 270 files.
- [The first managed-db run after converting is slower] → The analyzer cache key hashes the config, so each converted query set misses the cache once.

## Migration Plan

There are no steps or instructions for users (Decision 1). Rollback is reverting the change; the converted configs in the repository stay valid either way.
