# Proposal

## Why

pgc works out a query's types with its own in-memory rules, and asks PostgreSQL only if the config names a database. Those rules guess, and often answer `any` or a wrong type. They also accept queries that PostgreSQL would reject. So PostgreSQL should check every query, and check it first.

## What Changes

- **BREAKING**: `generate`, `compile`, `diff` and `vet` need a database. A query set without `database` fails with an error that says what to add.

- `database.uri` is the default way to provide one. You start PostgreSQL, for example in Docker, and apply your migrations before running pgc. pgc never applies them for you.

- PostgreSQL gets every query first. If it rejects the query, pgc stops there. Otherwise pgc works out names and nullability itself, and combines the two answers as it does today.

- For projects that already use a database, generated code stays the same. Errors in a query with `*` now point at the right place.

- **BREAKING**: a query that is valid only after pgc expands its `*` now fails, also for projects that already use a database, because PostgreSQL checks it as written. An example is `SELECT * FROM a JOIN b USING (id) UNION ALL SELECT 1, 'x', 2, 3.0`.

- **BREAKING**: projects that had no database get what database users have today:
  - `LIMIT` and `OFFSET` parameters become `int64` instead of `int32`.
  - Many `any` values get a real type, and some wrong types are corrected.
  - Queries PostgreSQL rejects now fail, with PostgreSQL's error message.
  - Some `db_type` overrides no longer apply to parameters, only to columns, because parameters use PostgreSQL's name for the type. Examples are overrides on `pg_catalog.numeric`, `pg_catalog.int8`, `timestamptz` or a domain. Overrides on `text`, `uuid` or `jsonb` keep working.
  - A parameter becomes `any` if its type is `bit`, an enum with a mixed-case name, or an enum in another schema on the `search_path`. For `bit`, as in `WHERE b = $1` with `b bit(3)`, it was `pgtype.Bits`.
  - An `int[][]` parameter becomes `[]int32` instead of `[][]int32`.
  - A parameter compared with a `cidr` column becomes `netip.Addr` instead of `netip.Prefix`.

- Schema files are still required. pgc builds the models from them, so they must match the database.

- `analyzer.database: false` keeps working for now. It is the only way left to run without a database.

## Out of scope

- Types that are wrong today even with a database, and the losses listed above. Fixing them means letting PostgreSQL's answer win everywhere, which is a follow-up.
- Removing `analyzer.database: false`. That is the next change.
- Any change to managed databases.
- New test cases.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `query-analysis`: a database is required, and PostgreSQL checks every query first.
- `vet-index-conventions`: index rules still open no connection, but `vet` now needs a database to analyze the queries.

## Impact

- Users: every config without `database` needs one. CI jobs that run `diff` or `vet` need a migrated PostgreSQL.
- Code: a small change in the compiler.
- Tests: three cases get corrected error positions. The no-database test run opts out.
- Contributors: PostgreSQL moves to 18.7 in the local test container and the tutorial (from 16) and in pgc's own CI (from 18.2). Remove the old container `sqlc_sqltest_docker_postgres` once.
- Docs: getting started, `generate`, `vet`, CI, managed databases and the config reference.
