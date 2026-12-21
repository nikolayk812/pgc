# Spec Delta

## MODIFIED Requirements

### Requirement: Only the built-in generators run
pgc SHALL generate code only through the generators compiled into the binary, configured as `gen.go` and `gen.json` on a query set. It SHALL NOT download, compile or execute any external code generator, whether a WASM module or a child process.

#### Scenario: Go generation is unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs
- **THEN** every retained case that uses `gen.go` passes against its committed Go golden files. Removing the external generators modified none of them. The goldens of cases that generate with the default `sql_package` were regenerated once, as `pgx/v5` output, by the change that made `pgx/v5` the only driver (spec go-driver-support)

#### Scenario: JSON generation is unchanged
- **WHEN** `sqlc generate` runs in `internal/endtoend/testdata/codegen_json`, whose query set has `gen.json` with `out: gen`, `indent: "  "` and `filename: codegen.json`
- **THEN** it writes `gen/codegen.json` byte for byte equal to the committed golden, including the `settings.codegen` object `{"out": "", "plugin": "", "options": "", "env": [], "process": null, "wasm": null}`
