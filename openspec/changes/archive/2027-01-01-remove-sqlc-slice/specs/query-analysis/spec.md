# Spec Delta

## ADDED Requirements

### Requirement: sqlc.slice is not supported
A query that calls `sqlc.slice` SHALL fail in `generate`, `compile`, `diff` and `vet` with the error for an unknown `sqlc.*` function, at the position of the call. Nothing SHALL be generated. A list is passed as an array parameter instead, with `= ANY(...)`.

#### Scenario: A query with sqlc.slice fails
- **WHEN** `sqlc generate` runs with a database in `sqlc_slice/postgresql/pgx/`, whose two queries hold `AND id IN (sqlc.slice(favourites))` on line 3 and `AND id IN (sqlc.slice('favourites'))` on line 7
- **THEN** it exits 1, writes no file, and stderr is exactly:
  ```
  # package querytest
  query.sql:3:14: function "sqlc.slice" does not exist
  query.sql:7:14: function "sqlc.slice" does not exist
  ```

#### Scenario: A list is passed with ANY
- **WHEN** `sqlc generate` runs with a database in `query_parameter_limit_to_two/postgresql/`, on `DELETE FROM authors WHERE id = ANY(sqlc.arg(ids)::bigint[]) AND name = $1`, where `id` is `BIGSERIAL`
- **THEN** it exits 0, the generated SQL holds `WHERE id = ANY($2::bigint[]) AND name = $1`, and the method is `DeleteAuthors(ctx context.Context, name string, ids []int64) error`

## MODIFIED Requirements

### Requirement: JSON output keeps its fields
The file written by `gen.json` SHALL keep every field it had before the core analyzer was removed, including `type_expr` on columns and `name` on parameters. `type_expr` SHALL always be `null` and the parameter `name` always empty, as they already are with the default analyzer. `is_sqlc_slice` on columns SHALL stay as well, and SHALL always be `false`.

#### Scenario: JSON output is byte-identical
- **WHEN** `sqlc generate` runs in `codegen_json/`, a PostgreSQL config with `gen.json`
- **THEN** `gen/codegen.json` matches the committed file byte for byte, and every column in it has `"type_expr": null` and `"is_sqlc_slice": false`

### Requirement: Names and nullability come from the query and schema files
With a database, the names of parameters and result columns, the effect of `sqlc.narg`, and nullability SHALL be worked out in memory from the query and the schema files, as before. If that yields a different number of columns than PostgreSQL reports, and the query has no `sqlc.embed`, PostgreSQL's columns SHALL be used. A column of a table is then not null if the table declares it so, and every other column is nullable.

#### Scenario: A computed column keeps pgc's name
- **WHEN** `sqlc generate` runs with a database in `coalesce/postgresql/pgx/v5/`, on `SELECT bar, bat, coalesce(bar, bat) FROM foo`
- **THEN** the third field of `CoalesceStringColumnsRow` is `Bar_2 string`, although PostgreSQL names the column `coalesce`

#### Scenario: A view column keeps the nullability of its source
- **WHEN** `sqlc generate` runs with a database in `create_view/postgresql/`, where `first_view` selects `val text not null` from `foo`
- **THEN** `GetFirst` returns `[]string`, although PostgreSQL marks every view column as nullable

#### Scenario: sqlc.narg makes a parameter nullable
- **WHEN** `sqlc generate` runs with a database in `sqlc_narg/postgresql/pgx/v5/`
- **THEN** the generated code is the committed golden, unmodified
