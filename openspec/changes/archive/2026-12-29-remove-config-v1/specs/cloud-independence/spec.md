# Spec Delta

## MODIFIED Requirements

### Requirement: The cloud config block is rejected
A version 2 config that declares a top-level `cloud` key SHALL fail while it is parsed. sqlc SHALL print its unknown-field error naming the key and its line, exit non-zero and generate nothing.

#### Scenario: A cloud block in a version 2 config fails to parse
- **WHEN** `sqlc generate` runs on this `sqlc.yaml`, with `query.sql` holding `-- name: Test :exec` / `SELECT 1;`:
  ```yaml
  version: "2"
  cloud:
    project: "01HAQMMECEYQYKFJN8MP16QC41"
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
    line 2: field cloud not found in type config.Config
  ```

#### Scenario: A cloud block in a version 1 config fails to parse
- **WHEN** `sqlc generate` runs on a `sqlc.yaml` with `version: "1"` and a top-level `cloud` key
- **THEN** it exits non-zero, writes nothing, and fails on its version before the `cloud` key is checked: its stderr is the invalid-version error (spec config-version), ending in `error parsing sqlc.yaml: invalid version number`
