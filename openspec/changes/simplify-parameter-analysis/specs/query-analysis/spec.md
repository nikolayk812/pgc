# Spec Delta

## ADDED Requirements

### Requirement: Parameter nullability comes from the query
PostgreSQL does not report whether a parameter may be NULL, so pgc SHALL work it out. `sqlc.narg` SHALL always make it nullable. A parameter assigned to a column or compared with one SHALL be not null exactly if the schema files declare that column `NOT NULL`. `LIMIT`, `OFFSET`, a function argument and a parameter with a cast SHALL be not null. Any other parameter SHALL be nullable.

#### Scenario: A parameter follows its column
- **WHEN** `sqlc generate` runs with a database in `enum/postgresql/pgx/v5/`, where `users` has `first_name varchar(255) NOT NULL` and `last_name varchar(255)`, on `INSERT INTO users (first_name, last_name, age, shoe_size, shirt_size) VALUES ($1, $2, $3, $4, $5)`
- **THEN** `NewUserParams` has `FirstName string` and `LastName pgtype.Text`

#### Scenario: A comparison follows its column
- **WHEN** `sqlc generate` runs with a database in `enum/postgresql/pgx/v5/`, where `shoe_size` is `size NOT NULL` and `shirt_size` is `size`, on `DELETE FROM users WHERE shoe_size = $1 AND shirt_size = $2`
- **THEN** `DeleteBySizeParams` has `ShoeSize Size` and `ShirtSize NullSize`

#### Scenario: LIMIT is not null
- **WHEN** `sqlc generate` runs with a database in `limit/pgx/v5/`, on `SELECT bar FROM foo LIMIT $1`
- **THEN** the method is `LimitMe(ctx context.Context, limit int64) ([]bool, error)`

### Requirement: A parameter pgc cannot trace does not fail the query
If pgc cannot trace one parameter of a query, all its parameters SHALL be nullable, and only those named with `@name`, `sqlc.arg` or `sqlc.narg` SHALL keep a name. A function that PostgreSQL knows and the schema files do not declare SHALL NOT make generation fail.

#### Scenario: A function the schema files do not declare
- **WHEN** `sqlc generate` runs with a database in `unknown_func/pgx/v5/`, on `SELECT id FROM foo WHERE id = frobnicate($1)`, where `schema.sql` creates `frobnicate` inside a `DO` block
- **THEN** it exits 0, and the method is `ListFoos(ctx context.Context, frobnicate string) (string, error)`

#### Scenario: A named argument of such a function
- **WHEN** `sqlc generate` runs with a database on a query `-- name: N :one` with `SELECT hidden(a => $1);`, and `schema.sql` creates `hidden(a text) RETURNS text` inside a `DO` block
- **THEN** it exits 0, prints nothing to stderr, and the method takes the parameter `a string`

#### Scenario: One parameter cannot be traced
- **WHEN** `sqlc generate` runs with a database in `cte_update/postgresql/pgx/`, whose query updates `attribute_value` inside a `WITH` clause, uses `@filter_value::bool`, `@value` and `@id`, and compares `@id` with the `NOT NULL` column `attribute_value.id`
- **THEN** `UpdateAttributeParams` has `FilterValue pgtype.Bool`, `Value pgtype.Text` and `ID pgtype.Int8`
