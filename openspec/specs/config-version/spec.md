# config-version Specification

## Purpose

Defines which configuration file versions pgc accepts: version 2 only. It covers what pgc prints for any other version, and which version `sqlc init` writes.

## Requirements

### Requirement: Version 2 is the only accepted config version
Every command that reads a config file SHALL accept only version `2`. Any other value, including `1`, quoted or not, SHALL fail with the invalid-version error before any other key is checked. The command SHALL exit non-zero and write nothing.

#### Scenario: A version 1 config is rejected
- **WHEN** `sqlc generate` runs on this `sqlc.yaml`, with `query.sql` holding `-- name: Test :exec` / `SELECT 1;`:
  ```yaml
  version: "1"
  packages:
  - path: db
    engine: postgresql
    schema: query.sql
    queries: query.sql
  ```
- **THEN** it exits 1, writes nothing, and its stderr is exactly:
  ```
  The configuration file has an invalid version number.
  The supported version can only be "2".
  error parsing sqlc.yaml: invalid version number
  ```

#### Scenario: An unquoted version 1 is rejected the same way
- **WHEN** `sqlc generate` runs on the same `sqlc.yaml` with `version: 1`
- **THEN** it exits 1, writes nothing, and prints the same stderr

### Requirement: A missing version asks for version 2
A config file without a `version` SHALL fail with an error that tells the user to set version 2 and does not offer version 1. The command SHALL exit non-zero and write nothing.

#### Scenario: A config without a version
- **WHEN** `sqlc generate` runs on a `sqlc.yaml` that holds only `sql: []`
- **THEN** it exits 1, writes nothing, and its stderr is exactly:
  ```
  The configuration file must have a version number.
  Set the version to 2 at the top of sqlc.json:

  {
    "version": "2"
    ...
  }
  error parsing sqlc.yaml: no version number
  ```

### Requirement: init writes a version 2 config
`sqlc init` SHALL write a version 2 config file and SHALL NOT offer a `--v1` flag. The `--v2` flag SHALL stay accepted and SHALL NOT change the file that is written.

#### Scenario: init and init --v2 write the same file
- **WHEN** `sqlc init` runs in an empty directory, and `sqlc init --v2` runs in another
- **THEN** both exit 0, and both write a `sqlc.yaml` that is exactly:
  ```yaml
  version: "2"
  servers: []
  sql: []
  overrides:
      go: null
  rules: []
  ```

#### Scenario: init --v1 is an unknown flag
- **WHEN** `sqlc init --v1` runs in an empty directory
- **THEN** it exits 1, writes no file, and its stderr is exactly `Error: unknown flag: --v1`

### Requirement: Dropping version 1 leaves generated code unchanged
Dropping version 1 SHALL NOT change what pgc generates or prints for the repository's own cases and examples. Each one that had a version 1 config, other than the deleted `deprecated_go_options_v1`, SHALL have an equivalent version 2 config and keep its committed output byte for byte.

#### Scenario: Converted cases keep their goldens
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs after the 265 version 1 configs under `internal/endtoend/testdata/` are converted
- **THEN** every converted case passes, and git shows no change to any `.go`, `.sql`, `exec.json` or `stderr` file in their directories

#### Scenario: Top-level rename and overrides keep working
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/rename/v1/pgx/v5` and in `internal/endtoend/testdata/overrides_nullable/postgresql/pgx/v5`, whose version 1 top-level `rename` and `overrides` became `overrides.go.rename` and `overrides.go.overrides`
- **THEN** both succeed and write their committed goldens, unmodified

#### Scenario: Converted examples keep their code
- **WHEN** `go test ./internal/endtoend -run 'TestExamples$'` runs after `examples/{batch,booktest,jets,ondeck}/sqlc.json` are converted
- **THEN** every example passes, and git shows no change to any other file under `examples/`

### Requirement: The repository carries no version 1 config
The repository SHALL hold no version 1 config file, parser or JSON schema, and no documentation of the version 1 format or of how to migrate from it. `openspec/changes/archive/` and `docs/reference/changelog.md` are exempt.

#### Scenario: No version 1 configs remain
- **WHEN** every `sqlc.json`, `sqlc.yaml` and `sqlc.yml` under `internal/endtoend/testdata/` and `examples/` is read
- **THEN** each one has version `2`

#### Scenario: No version 1 code or schema remains
- **WHEN** `internal/config/` is listed
- **THEN** it holds no `v_one.go` and no `v_one.json`, and `v_two.json` is its only JSON schema

#### Scenario: The docs do not describe version 1
- **WHEN** the files under `docs/`, except `docs/reference/changelog.md`, are searched for a config with version `1` and for a section on migrating from it
- **THEN** there are no matches, and the introduction of `docs/reference/config.md` says that `version` must be `"2"`
