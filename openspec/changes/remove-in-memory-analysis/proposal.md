# Proposal

## Why

PostgreSQL now checks every query first. The old in-memory mode can still be selected with `analyzer.database: false`, and most tests still use it. Two modes mean two sets of test results, and answers that differ.

## What Changes

- **BREAKING**: a database is always required. Without `database`, a config fails, also if it sets `analyzer.database: false`.

- `analyzer.database` and `strict_function_checks` are still accepted but have no effect, and pgc prints no warning.

- **BREAKING**: `sqlc.slice` next to other values, as in `id IN (0, sqlc.slice('ids'))`, fails with an error. Today a project with a database gets no error, and the generated code is wrong.

- For projects that already use a database, all other generated code stays the same.

- **BREAKING**: projects that used `analyzer.database: false` get the changes that `require-database-analysis` lists for projects without a database. Some parameters get worse, as in sqlc with a database. They are:

  - Some `db_type` overrides apply to columns but not to parameters, because a parameter has PostgreSQL's name for the type. Examples are `pg_catalog.numeric`, `timestamptz` or a domain.
  - A parameter becomes `any` if its type is `bit`, or an enum or composite type that has capital letters or is in another schema on the `search_path`.
  - An `int[][]` parameter becomes `[]int32` instead of `[][]int32`.
  - A parameter compared with a `cidr` column becomes `netip.Addr` instead of `netip.Prefix`.

## Out of scope

- Simplifying how pgc reads the parsed query. That code still runs after PostgreSQL's check, and stays as it is.
- Parameter names, and the nullability of parameters and result columns. Both are planned as follow-ups.
- Which types and column names win when PostgreSQL and pgc disagree. Also a follow-up.
- `strict_order_by`, which keeps working.
- Managed databases, and leftovers of other database engines.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `query-analysis`: a database is always required, two old options have no effect, and a misused `sqlc.slice` is reported.
- `cloud-independence`: one scenario names a test run that no longer exists.

## Impact

- Code: a small edit in the compiler, mostly deletions. Most of the change is in tests.
- Tests: one run instead of two. `go test ./...` now needs PostgreSQL or Docker, and fails with a clear message without them.
- Docs: the config reference and the contributor guides.
