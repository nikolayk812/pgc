# Proposal

## Why

The catalog now records each table's indexes (`catalog.Table.Indexes`, spec `catalog-indexes`), but nothing reads them. They were recorded for a `vet` lint: a query that filters a table by equality on a column no index starts with will scan the table. More index rules will follow, some exact and some only heuristic, so each one must be switched on or off by its own name.

This change is version 1. It checks only the simplest queries, so that the code stays small and close to upstream sqlc. Other query shapes come later, each as its own change.

## What Changes

- **New built-in vet rule `pgc/index/leading-column`.** It checks a top-level SELECT, UPDATE or DELETE on exactly one table whose WHERE is only `column = value` conditions joined by AND. It reports the columns when none of them is the first key of an index. One indexed column is enough. Each finding is one stderr line, and makes `vet` exit 1:
  `<file>: <query>: pgc/index/leading-column: <table>.<col> is filtered by equality but no index on <table> has <col> as its leading key`
- **Silent about everything else.** Any other statement or condition reports nothing (design.md, "Not covered yet").
- **Same switch as every vet rule.** The rule runs only for `sql[]` packages that list its name in `rules`, and `-- @sqlc-vet-disable pgc/index/leading-column` silences it for one query. There is no severity level and no wildcard.
- **A small list of Go rules.** The new package `internal/vetrule` lists the built-in Go rules, and `vet` runs them next to `sqlc/db-prepare`. A later index rule is added there and does not touch `vet.go`.
- **Views are not supported.** Every `pgc/index/` rule skips views of any kind, materialized ones included. To tell them apart, `catalog.Table` gains `View bool`.
- **No change to generated code**, the plugin request, `generate`, `analyze`, or the vet protobuf and CEL environment. A config that lists no `pgc/index/` rule gets the same `vet` output as before.

Engines: pgc has only **PostgreSQL**. A config naming any other engine still fails with `error creating compiler: unknown engine: <engine>`.

Out of scope:
- the query shapes in design.md, "Not covered yet"
- other index rules, such as composite prefix, range, ORDER BY and join keys
- a severity or warning level, and a `pgc/index/*` wildcard
- index checks on views
- CEL access to indexes, and EXPLAIN-based checks

## Capabilities

### New Capabilities
- `vet-index-conventions`: built-in `vet` rules under `pgc/index/` that check queries against the catalog's indexes. This covers how they are switched on and off, what they check and skip, and their exact messages.

### Modified Capabilities
- `catalog-indexes`: "Recording indexes changes no other output" gains one exception. `vet` output changes when a package lists a `pgc/index/` rule.

## Impact

- `internal/vetrule` (new): the rule list and the `pgc/index/leading-column` check, about 200 lines in two files.
- `internal/cmd/vet.go`: about 15 lines that register and run the Go rules.
- `internal/sql/catalog` and `internal/sql/ast`: `Table.View` and the constant `ObjectTypeMatView`.
- `docs/howto/vet.md`: a section for the rule.
- Tests: two new `vet` cases under `internal/endtoend/testdata/`. No existing golden changes.
- Users: nothing changes until a config lists the rule.
