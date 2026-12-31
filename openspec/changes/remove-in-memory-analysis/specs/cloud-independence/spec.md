# Spec Delta

## MODIFIED Requirements

### Requirement: Managed databases use only configured servers
A query set with `database.managed: true` SHALL get its database from a server in the config's `servers` list, as it does today. Neither `generate`, `vet` nor `createdb` SHALL fall back to a hosted database service.

#### Scenario: Managed-database replay is unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` runs with `POSTGRESQL_SERVER_URI` pointing at a local PostgreSQL server, which gives every query set a managed database on that server
- **THEN** every case passes

#### Scenario: createdb still prints a local database URI
- **WHEN** `sqlc createdb` runs on a config with a `servers` entry for a local PostgreSQL and one query set with `database.managed: true`
- **THEN** it exits 0 and prints a connection URI on that server for a database named `sqlc_createdb_<timestamp>_<hash>`
