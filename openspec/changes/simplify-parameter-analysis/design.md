# Design

## Context

PostgreSQL answers first. pgc then fills in what PostgreSQL does not report. For parameters that is the name, whether NULL is allowed, and the table column behind it, which `column` overrides need.

The results below come from trial runs in a copy of the repository, with PostgreSQL 18.7.

## Decisions

### Keep nullability in the parameter search

The search finds the column a parameter belongs to. That one lookup gives both the name and `NOT NULL`, so nullability costs only 8 lines of its own.

Rejected: making every parameter nullable, or every one not null. That would save those 8 lines and change the expected code of 116 or 51 test cases.

### Delete only what has no effect

Only about 35 of the 670 deleted lines work out types. The rest never runs, repeats PostgreSQL's checks, or builds error messages that nobody sees.

The parameter search itself shrinks from 845 to about 590 lines. What is left finds names.

### Keep the type name of a cast

A parameter with a cast keeps the type name the query uses, such as `timestamptz`. PostgreSQL calls it `pg_catalog.timestamptz`, so an override on `timestamptz` alone would stop working for it.

Rejected: PostgreSQL's name everywhere. No test case would change, but users with such an override would get different code.

### Parameters before columns

The two parts share only the small function that calls them both and the one that merges the answers. Neither order repeats work. Parameters go first because they need no decision about generated code.

## Risks / Trade-offs

- **Failures are harder to debug.** pgc already ignored its own errors about parameters. Now it no longer creates them.

## Follow-up: result columns

**Nullability does not block most of the deletion in the columns code.** That code also works out the columns of views in the schema files, for `models.go`, and expands `*` inside `WITH` and subqueries. Both need it, whoever decides nullability. It can shrink a lot only once the catalog comes from PostgreSQL.

PostgreSQL's own answer is not safe alone. It calls a column never null if its table says so, even on the optional side of a `LEFT JOIN`. pgc gets plain outer joins right, but wrongly calls many expressions never null, such as `max(x)`, `x::text` or a joined subquery.

I checked 164 result columns against real rows:

| Option | Lines deleted now | Test cases changed | Wrongly never null | Nullable without need |
|---|---|---|---|---|
| A: keep pgc's rules | 216 | 0 | 41 | 6 |
| A, then repair the rules | 216, about 150 added | 17 | 6 | 11 |
| B: PostgreSQL plus a list of outer joins | 216, about 150 added | 51 | 0 | about 28 |
| B, with view columns from the schema files | the same | 47 | 3 | about 24 |
| C: PostgreSQL only | 216 | 78 | 29 | 37 |
| C, all nullable if there is an outer join | 216 | 77 | 0 | 59 |

Recommended order:

1. Option A: delete what has no effect. No generated code changes.

2. Repair the rules, in small steps. Each one changes generated code, for example `max(x)` from `string` to `pgtype.Text`. Start with a fix that changes no test case: when pgc's analysis fails, columns of a query with an outer join become nullable.

3. Look at option B again when the catalog comes from PostgreSQL. By reading the code, roughly 500 of the 760 remaining lines could then go.

The choice between repairing the rules and option B is the user's. Option B is safer, but `i + 1`, `upper(name)`, `name::text` and every `UNION` column become nullable, where sqlc has plain Go types.

**Types of result columns.** pgc and PostgreSQL agree on almost all of them. Letting PostgreSQL win for computed columns changes no test case and fixes mixed types, such as `int` and `bigint` in a `UNION`. It also breaks overrides on `timestamptz` alone for casts and `coalesce`, so overrides must first match both spellings.
