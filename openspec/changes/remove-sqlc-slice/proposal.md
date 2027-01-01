# Proposal

## Why

`sqlc.slice` was made for MySQL and SQLite, whose drivers cannot send a list as one value. PostgreSQL can, with `= ANY(...)`, so pgc does not need it.

It also misleads. `IN (sqlc.slice(ids))` generates code that compiles, but every call fails, because pgx cannot send a list to `IN ($1)`.

## What Changes

- **BREAKING**: a query with `sqlc.slice(...)` now fails, and no code is generated:

  ```
  query.sql:3:14: function "sqlc.slice" does not exist
  ```

- `IN (sqlc.slice(ids))` never worked at run time. The error now comes earlier.

- `= ANY(sqlc.slice(ids))` does work today and has to be changed. Write `sqlc.arg` instead of `sqlc.slice`; the generated code stays the same, except for columns with a Go type override of their own.

- For such a column, set with the `column` option, `= ANY(sqlc.slice(ids))` gave a slice of the override type, such as `[]AuthorID`. The recommended form below gives a slice of the plain type, such as `[]int64`, so callers have to convert. Overrides by `db_type` give the same result as before.

- Generated code for all other queries does not change.

- The code that prepares queries loses its unused MySQL, SQLite and ClickHouse support. Users see no difference, because pgc already rejects these engines.

- The JSON output keeps its `is_sqlc_slice` field, which is now always `false`.

The recommended form is the one the docs already show. Keep the cast: without it, a parameter with such an override is a single value, not a slice.

```sql
WHERE id = ANY(sqlc.arg('ids')::int[])
```

## Out of scope

- `sqlc.arg`, `sqlc.narg`, `sqlc.embed` and `@name`.
- Leftovers of MySQL and SQLite in other places.
- Moving, renaming or simplifying other code.
- New test cases.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `query-analysis`: `sqlc.slice` is rejected, and its JSON field is always `false`.

## Impact

- Code: mostly deletions, about 240 lines, plus two regenerated files.
- Tests: two existing end-to-end cases change, and the MySQL and SQLite test files of the query preparation step are deleted. No case is added.
- Docs: the `sqlc.slice` section of the macros page.
