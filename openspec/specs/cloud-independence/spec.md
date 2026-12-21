# cloud-independence Specification

## Purpose

Defines that pgc works without any hosted service. It has no sqlc Cloud commands, config or credentials, and it creates managed databases only on database servers the user configures.

## Requirements

### Requirement: No sqlc Cloud commands
The CLI SHALL NOT offer the `push` command, its `upload` alias, or the `verify` command. Invoking any of them SHALL fail as an unknown command, exit 1, and contact no server.

#### Scenario: push is an unknown command
- **WHEN** `sqlc push` runs in a directory holding a valid `sqlc.yaml`
- **THEN** it exits 1 and its stderr is exactly:
  ```
  Error: unknown command "push" for "sqlc"
  Run 'sqlc --help' for usage.
  ```

#### Scenario: upload is an unknown command
- **WHEN** `sqlc upload` runs in a directory holding a valid `sqlc.yaml`
- **THEN** it exits 1 and its stderr is exactly:
  ```
  Error: unknown command "upload" for "sqlc"
  Run 'sqlc --help' for usage.
  ```

#### Scenario: verify is an unknown command
- **WHEN** `sqlc verify --against main` runs in a directory holding a valid `sqlc.yaml`
- **THEN** it exits 1 and its stderr is exactly:
  ```
  Error: unknown command "verify" for "sqlc"
  Run 'sqlc --help' for usage.
  ```

#### Scenario: help lists no Cloud commands
- **WHEN** `sqlc --help` runs
- **THEN** its list of available commands has neither `push` nor `verify`

### Requirement: The cloud config block is rejected
A version 1 or version 2 config that declares a top-level `cloud` key SHALL fail while it is parsed. sqlc SHALL print its unknown-field error naming the key and its line, exit non-zero and generate nothing.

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
- **WHEN** `sqlc generate` runs on this `sqlc.yaml`, with `query.sql` holding `-- name: Test :exec` / `SELECT 1;`:
  ```yaml
  version: "1"
  cloud:
    project: "01HAQMMECEYQYKFJN8MP16QC41"
  packages:
  - path: db
    engine: postgresql
    schema: query.sql
    queries: query.sql
  ```
- **THEN** it exits non-zero, writes nothing, and its stderr is exactly:
  ```
  error parsing sqlc.yaml: yaml: unmarshal errors:
    line 2: field cloud not found in type config.V1GenerateSettings
  ```

### Requirement: SQLC_AUTH_TOKEN is ignored
pgc SHALL NOT read the `SQLC_AUTH_TOKEN` environment variable. Its value, including one that does not start with `sqlc_`, SHALL NOT change what any command does or prints.

#### Scenario: A malformed token no longer fails generation
- **WHEN** `SQLC_AUTH_TOKEN=invalid sqlc generate` runs on a valid PostgreSQL config with `gen.go`
- **THEN** it exits 0 and generates the same files as without the variable. It does not print `$SQLC_AUTH_TOKEN doesn't start with "sqlc_"`

### Requirement: Managed databases use only configured servers
A query set with `database.managed: true` SHALL get its database from a server in the config's `servers` list, as it does today. Neither `generate`, `vet` nor `createdb` SHALL fall back to a hosted database service.

#### Scenario: Managed-database replay is unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/managed-db'` runs with `POSTGRESQL_SERVER_URI` pointing at a local PostgreSQL server
- **THEN** every case passes or fails exactly as in the pre-change baseline

#### Scenario: createdb still prints a local database URI
- **WHEN** `sqlc createdb` runs on a config with a `servers` entry for a local PostgreSQL and one query set with `database.managed: true`
- **THEN** it exits 0 and prints a connection URI on that server for a database named `sqlc_createdb_<timestamp>_<hash>`

### Requirement: The repository carries no hosted-service client
The repository SHALL hold no client, generated gRPC stubs, upload bundler, dependency, or documentation for sqlc Cloud or its hosted managed databases. Links to upstream release history are exempt.

#### Scenario: No Cloud endpoints remain
- **WHEN** the tracked files (`git grep`) outside `openspec/` and `docs/reference/changelog.md` are searched for `grpc.sqlc.dev`, `dashboard.sqlc.dev` and `SQLC_AUTH_TOKEN`
- **THEN** there are no matches

#### Scenario: Cloud packages are gone
- **WHEN** `internal/` is listed
- **THEN** it has no `bundler`, `quickdb` or `rpc` directory

#### Scenario: The Cloud credentials module is no longer a dependency
- **WHEN** the root `go.mod` and `go.sum` are searched for `github.com/riza-io/grpc-go` after `go mod tidy`
- **THEN** there are no matches
