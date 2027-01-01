# Proposal

## Why

PostgreSQL tells pgc the type of every query parameter. pgc still works out the same types itself and throws them away. It also repeats checks that PostgreSQL has already done.

This is the first of two steps to simplify query analysis. Parameters come first, because nothing in the generated code has to change.

## What Changes

- pgc stops working out parameter types. They come from PostgreSQL, as they already do in the result.

- pgc stops checking `INSERT` values and function arguments itself. PostgreSQL has checked them before, and pgc ignored its own answer.

- Code for `BETWEEN` and `IN` that never runs is deleted.

- **Generated code does not change.** All expected test files stay as they are.

- One crash goes away. A query that calls a function pgc does not know, with a named argument, made pgc panic. An example is a function from an extension, called as `hidden(a => $1)`. It now generates code.

What stays the same:

- Parameter names still come from the query, because PostgreSQL does not report names.

- Whether a parameter accepts NULL also still comes from the query and the schema files. PostgreSQL does not report that either.

## Out of scope

- Result columns. They are the second step, outlined in design.md.

- Queries where pgc cannot trace one parameter. All parameters then accept NULL, as today.

- Type overrides. An override on `timestamptz` alone still does not apply to a parameter without a cast. Use `pg_catalog.timestamptz` as well.

- New test cases, and moving or renaming code.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `query-analysis`: states when a parameter accepts NULL. This describes today's behaviour, and adds that an unknown function with a named argument no longer crashes pgc.

## Impact

- Code: about 670 lines deleted and 45 added, mostly in the compiler.
- Tests: none added, changed or deleted.
- Docs and config: no change.
