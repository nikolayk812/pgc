# code-generators Specification

## Purpose

Defines which code generators pgc runs: only the `go` and `json` generators built into the binary. External WASM and process plugins, and the config keys that declared them, are not accepted.

## Requirements

### Requirement: Only the built-in generators run
pgc SHALL generate code only through the generators compiled into the binary, configured as `gen.go` and `gen.json` on a query set. It SHALL NOT download, compile or execute any external code generator, whether a WASM module or a child process.

#### Scenario: Go generation is unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs
- **THEN** every retained case that uses `gen.go` passes against its committed Go golden files. Removing the external generators modified none of them. The goldens of cases that generate with the default `sql_package` were regenerated once, as `pgx/v5` output, by the change that made `pgx/v5` the only driver (spec go-driver-support)

#### Scenario: JSON generation is unchanged
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/codegen_json`, whose query set has `gen.json` with `out: gen`, `indent: "  "` and `filename: codegen.json`
- **THEN** it writes `gen/codegen.json` byte for byte equal to the committed golden, including the `settings.codegen` object `{"out": "", "plugin": "", "options": "", "env": [], "process": null, "wasm": null}`

### Requirement: Top-level plugins are rejected
A config that declares a top-level `plugins` key SHALL fail while it is parsed. sqlc SHALL print its unknown-field error naming the key and its line, exit non-zero and generate nothing, whatever the plugin's type (`wasm` or `process`).

#### Scenario: A plugins block fails to parse
- **WHEN** `sqlc generate` runs on this `sqlc.yaml`, with `query.sql` holding `-- name: Test :exec` / `SELECT 1;`:
  ```yaml
  version: "2"
  plugins:
  - name: jsonb
    process:
      cmd: sqlc-gen-json
  sql:
  - engine: postgresql
    schema: query.sql
    queries: query.sql
    gen:
      go:
        package: db
        out: db
  ```
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  error parsing sqlc.yaml: yaml: unmarshal errors:
    line 2: field plugins not found in type config.Config
  ```

### Requirement: Per-query-set codegen entries are rejected
A query set that declares a `codegen` key, the list that routed a query set to a named plugin, SHALL fail while the config is parsed, with the unknown-field error naming the key and its line. Nothing SHALL be generated.

#### Scenario: A codegen entry fails to parse
- **WHEN** `sqlc generate` runs on this `sqlc.yaml`, with `query.sql` holding `-- name: Test :exec` / `SELECT 1;`:
  ```yaml
  version: "2"
  sql:
  - engine: postgresql
    schema: query.sql
    queries: query.sql
    codegen:
    - out: gen
      plugin: greeter
  ```
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  error parsing sqlc.yaml: yaml: unmarshal errors:
    line 6: field codegen not found in type config.SQL
  ```

### Requirement: Top-level plugin options are rejected
A config that declares a top-level `options` key, which held per-plugin global options, SHALL fail while it is parsed, with the unknown-field error naming the key and its line. Nothing SHALL be generated.

#### Scenario: An options block fails to parse
- **WHEN** `sqlc generate` runs on this `sqlc.yaml`, with `query.sql` holding `-- name: Test :exec` / `SELECT 1;`:
  ```yaml
  version: "2"
  options:
    greeter:
      greeting: hello
  sql:
  - engine: postgresql
    schema: query.sql
    queries: query.sql
    gen:
      go:
        package: db
        out: db
  ```
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  error parsing sqlc.yaml: yaml: unmarshal errors:
    line 2: field options not found in type config.Config
  ```

### Requirement: The repository carries no external generator runner
The repository SHALL hold no WASM or process plugin runner, plugin test helper, plugin end-to-end case, or CI workflow for an external language plugin. The standalone `sqlc-gen-json` binary and the plugin request/response protocol used by the built-in generators SHALL remain.

#### Scenario: Only the in-process handler remains under internal/ext
- **WHEN** `internal/ext/` is listed
- **THEN** it holds `handler.go` and nothing else

#### Scenario: No plugin cases remain
- **WHEN** `internal/endtoend/testdata/` is listed
- **THEN** no directory name starts with `process_plugin_` or `wasm_plugin_`

#### Scenario: The WASM runtime is no longer a dependency
- **WHEN** the root `go.mod` and `go.sum` are searched for `github.com/tetratelabs/wazero` after `go mod tidy`
- **THEN** there are no matches

#### Scenario: The standalone JSON generator still builds
- **WHEN** `go build ./cmd/sqlc-gen-json/` runs at the repository root
- **THEN** it succeeds
