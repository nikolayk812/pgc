# Spec Delta

## MODIFIED Requirements

### Requirement: Index rules run only where listed
A `pgc/index/<subrule>` rule SHALL run for a `sql[]` package only when its `rules` lists the full name; there is no wildcard. The rule opens no database connection, though `vet` itself needs one to analyze queries. Each finding prints one stderr line and makes `vet` exit 1. `-- @sqlc-vet-disable <name>` on a query, or a bare `-- @sqlc-vet-disable`, SHALL silence it for that query. There is no severity, warning level or confidence setting.

#### Scenario: Listed, disabled and unlisted
- **WHEN** `sqlc vet` runs in `vet_index_leading_column_disable/`. Its `sqlc.yaml` (version 2) has two PostgreSQL packages on `schema.sql`, which holds `CREATE TABLE tags (id bigint PRIMARY KEY, label text NOT NULL);`:
  - package one reads `query.sql` and lists `rules: [pgc/index/leading-column]`. Its queries:
    - `-- name: GetByLabel :one` / `SELECT id FROM tags WHERE label = $1;`
    - `-- name: GetByLabelAllowed :one` / `-- @sqlc-vet-disable pgc/index/leading-column` / the same SELECT
    - `-- name: GetByLabelAllDisabled :one` / `-- @sqlc-vet-disable` / the same SELECT
  - package two reads `unlisted.sql`, lists no `rules`, and holds `-- name: GetByLabelUnlisted :one` / the same SELECT
- **THEN** `vet` exits 1, and stderr is exactly:
  ```
  query.sql: GetByLabel: pgc/index/leading-column: tags.label is filtered by equality but no index on tags has label as its leading key
  ```
