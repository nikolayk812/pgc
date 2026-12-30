# Proposal

## Why

pgc has two query analyzers. The default one works in memory. The second, the "core analyzer", keeps its catalog in SQLite and is an experiment that is off by default.

Query analysis will later move to PostgreSQL itself. Until then the second analyzer only confuses people and agents working in the code, so it goes first.

## What Changes

- The core analyzer, its SQLite catalog and everything that only serves them are deleted.

- Generated code does not change for anyone who has not set the experiment. The same holds for `vet`, `parse`, `fmt` and their error messages.

- **BREAKING**, only for users who set `SQLCEXPERIMENT=coreanalyzer`: the setting is silently ignored, like any unknown experiment. The default analyzer runs, and some generated code may differ, such as the row type of a `SELECT *` from a CTE.

- **BREAKING**: the `sqlc analyze` command is removed, with its docs page. It always ran on the core analyzer, with or without the experiment, so it cannot outlive it. Running it prints `unknown command "analyze" for "sqlc"`.

- Nothing replaces the command. No other command depends on it.

### Out of scope

- The future analysis by PostgreSQL. Nothing here prepares for it.

- Moving files, renaming packages, or cleaning up code that stays.

- Leftovers of other database engines, such as those in `vet`.

## Capabilities

### New Capabilities

- `query-analysis`: which analyzer pgc uses, and what happens to the old experiment name and the `analyze` command.

### Modified Capabilities

- `engine-support` and `catalog-indexes`: each promises that `analyze` output does not change. That mention is dropped.

## Impact

- **Code**: about 8,900 lines of the core analyzer go, plus the `analyze` command and the compiler code that calls the core.

- **Dependencies**: the SQLite library is no longer needed.

- **Tests**: the optional `core` test run, one core-only case and the eight `analyze` cases go.

- **Tooling**: the generator of PostgreSQL's built-in function lists stays, because the default analyzer needs them.

- **Docs**: the `analyze` page goes. The command list, the environment variables page and three `CLAUDE.md` guides are updated.
