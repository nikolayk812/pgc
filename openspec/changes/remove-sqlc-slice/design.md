# Design

## Context

Before a query reaches PostgreSQL, pgc replaces `sqlc.*` calls with plain SQL. For `sqlc.slice` it writes a normal placeholder and sets a mark. The mark travels through the compiler to the Go generator, which then makes the parameter a Go slice.

We delete the call, the mark and everything that only passes the mark on. The same step also loses its unused MySQL, SQLite and ClickHouse support.

A trial removal of `sqlc.slice` in a copy of the repository passed the tests, except one case that needs PostgreSQL 18 and has nothing to do with `sqlc.slice`.

## Decisions

### The existing error for unknown functions

A query with `sqlc.slice` gets the error that any unknown `sqlc.*` function already gets: `function "sqlc.slice" does not exist`, with file, line and column. This needs no new code. The macros page explains what to write instead.

Rejected: a special message that suggests `= ANY`. It is more helpful, but it keeps code for a feature we are removing.

### Keep the field in the JSON output

`is_sqlc_slice` stays in the plugin format, and is always `false`. Tools written for sqlc's format keep working, and an existing spec already requires the JSON output to keep its fields.

Rejected: removing it. That would change every user's JSON output and delete about 2,500 lines from one expected file, with no benefit for users.

### Remove the internal copy of the field

pgc has a second, internal format with the same field. No user sees it, so the field goes, and two generated files are regenerated.

Regenerating also corrects an old module path stored in one of them. That adds about ten changed lines unrelated to `sqlc.slice`.

### Change the two existing cases

- `sqlc_slice` keeps its queries and now expects the error. Its generated Go code is deleted.

- `query_parameter_limit_to_two` tests when parameters become a struct, and one of its queries happens to use `sqlc.slice`. That query switches to `= ANY`, so the case still covers a list next to another parameter. The Go method keeps its signature.

Rejected: deleting `sqlc_slice`. Then nothing would show that the macro is rejected.

## Risks / Trade-offs

- **Queries with `= ANY(sqlc.slice(ids))` stop generating.** This is a new difference from sqlc, and we accept it. The fix is one word per query, or that and a cast, and the error shows where.

- **A list no longer gets the Go type override of its column.** With the cast, the parameter is a slice of the plain type. Without it, the parameter is a single value and cannot hold a list, which is how `sqlc.arg` already behaved.

  We document this and do not fix it. The Go generator cannot tell a list of values from a column that is itself an array, so a fix needs a new lookup or a new mark. It would also change code that existing `= ANY` queries generate.

## Follow-ups

- Remove other MySQL and SQLite leftovers: the vet protos, `internal/cmd/vet.go`, `internal/compiler`, `internal/sql/ast` and the docs.
- Apply a `column` override to a list compared with `= ANY(sqlc.arg(ids))`, as a slice of the override type. An override on an array column must keep its type.
