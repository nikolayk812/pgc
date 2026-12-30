# Design

## Context

With a `database` configured, pgc today analyzes a query in memory first, then asks PostgreSQL, and combines the two answers. Without one, the in-memory answer is all there is.

This change makes the database required and asks PostgreSQL first. How the answers are combined stays the same.

## Decisions

### Ask PostgreSQL first

1. Replace the sqlc syntax with plain SQL.
2. Send the query to PostgreSQL. If it is rejected, report the error and stop.
3. Read the parsed query for names, nullability and the columns behind `*`.
4. If the query has a `*`, send the expanded query to PostgreSQL too.
5. Combine the two answers.

### Check a query with `*` twice

The generated code lists column names instead of `*`, so it holds a different query. With `JOIN ... USING`, for example, PostgreSQL returns the shared column once and our expansion lists it twice.

We therefore use the second answer, which always matches the generated SQL. `sqlc.embed` counts as a `*`.

Rejected: checking only the original query. A mistake in our expansion would then surface when the user's program runs.

### Keep today's way of combining the answers

| From PostgreSQL | From pgc |
|---|---|
| Types of parameters | Names of parameters and result columns |
| Types of computed columns | Types of table and view columns, and of casts |
| | Type of `coalesce(a, b)`: that of `a` |
| | Types of all columns in a query with `sqlc.embed` |
| | Nullability |

So generated code does not change for projects that already use a database, and the diff stays small. Some types also stay wrong:

- A view column computed as `price * qty` can be `int32`.
- `coalesce(a, b)` with an `int` and a `bigint` column is `int32`.
- With `n numeric`, `n + 1` next to a `sqlc.embed` is `int32`.

Rejected: letting PostgreSQL's types and column names win everywhere. We built it, and it corrects these types. But it needs a lot of code to match type names, and it renames fields and changes `db_type` overrides for database users.

### Keep our own nullability rules

PostgreSQL only knows whether a table column was declared `NOT NULL`. Our rules also understand outer joins and see through views.

Rejected: using PostgreSQL's flag, alone or combined with ours. Every view column and even `count(*)` would become nullable.

Our rules have known mistakes, all of which exist today:

- Some values are reported not null but can be null, such as `max(x)` over no rows or `NULLIF(a, b)`. Reading a null then fails at run time.
- Many `CASE` and `COALESCE` results are reported nullable but never are.

### Fail when there is no database

We don't fall back to in-memory analysis. The generated code would then depend on whether Docker was running.

`analyzer.database: false` stays until the next change. The examples and the test run without a database need it.

## Risks / Trade-offs

- **Projects without a database can lose types they have today**: overrides on parameters, some enum parameters, and `bit` and `int[][]` parameters. The proposal lists them. `analyzer.database: false` avoids this for now.

- **The database and the schema files can drift apart.** PostgreSQL catches a missing table or column, but a changed type or `NOT NULL` can go unnoticed.

- **An error found only by the second check can point at the wrong place**, because PostgreSQL sees the expanded text.

- **If PostgreSQL is down, the error is printed once per query.**

- **The new "no database" error has no automated test**, because no cases are added. It is checked by hand.

## Follow-ups

- Remove `analyzer.database: false` and the test run that needs it. This is `remove-in-memory-analysis`.
- Let PostgreSQL's types and column names win, also next to `sqlc.embed`, and find enums in other schemas. This fixes the wrong types and the losses above. What we learned is in the tasks of `remove-in-memory-analysis`.
- Improve nullability.
- Print one error if PostgreSQL is down, and use the start of the query when an error has no position.
- Revisit managed databases, which never drop old databases.
