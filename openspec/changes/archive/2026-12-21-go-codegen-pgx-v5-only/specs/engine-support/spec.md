# Spec Delta

## MODIFIED Requirements

### Requirement: PostgreSQL output is unchanged
Removing the other engines SHALL NOT change anything sqlc produces for a PostgreSQL configuration: generated code, `vet`, `parse`, `analyze` and `fmt` output, and error messages.

#### Scenario: Existing PostgreSQL cases pass unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs
- **THEN** every retained case passes against its committed golden output. Removing the engines modified none of them. The goldens of cases that generate with the default `sql_package` were regenerated once, as `pgx/v5` output, by the change that made `pgx/v5` the only driver (spec go-driver-support)
