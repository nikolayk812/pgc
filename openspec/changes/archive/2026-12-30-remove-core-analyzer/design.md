# Design

## Context

The two analyzers are almost separate. A single switch in the compiler picks one, and the default analyzer never runs core code to analyze a query.

They share one thing: the lists of PostgreSQL's built-in functions and system tables. The default analyzer reads them through a small package that lives inside the core directory, so that directory cannot disappear completely.

## Decisions

### Remove `sqlc analyze` with the analyzer

The command is the only thing that always runs on the core analyzer. We delete it, its docs page and its eight test cases, and add no replacement or special error.

It could run on the default analyzer instead. But 80 of the 136 values in its test cases would change, 27 of them losing a length or precision, for a command nobody here uses.

### Delete the analyzer, keep the reader of the built-in lists

We delete the core analyzer, its catalog and the compiler code that calls it. The reader (`internal/core/seed`) stays where it is, cut down to what the default analyzer uses.

This leaves a directory named `core` with only the reader in it. Moving the reader would be tidier, but this change moves no files.

### Delete the type data only the core analyzer read

PostgreSQL's types, operators and conversion rules are stored next to the function lists, but only the core analyzer reads them. We delete those files, and the generator (goldeneye) stops producing the ones it owned.

Keeping them would leave data that looks used and is not.

### Keep the unused fields in the JSON output

`gen.json` prints a type description field that only the core analyzer ever filled. It is `null` for everyone else, and it stays that way.

Removing the field would change the JSON file of every `gen.json` user for no benefit.

### Ignore the old experiment name silently

`SQLCEXPERIMENT` already ignores names it does not know, so `coreanalyzer` becomes one of them. The variable itself stays, with no experiments defined.

A warning would be new behaviour for a flag that was off by default.

### Keep one test for the old name, delete the other

Two test cases turn the experiment on. One gives the same result with the default analyzer, so it stays unchanged and proves that the old setting is harmless.

The other expects output only the core analyzer produces, so it is deleted.

### No test case for the removed command

The test suite can only run commands that exist, so the "unknown command" error is checked by hand. It is the standard error for any unknown command, not new code.

## Risks / Trade-offs

- A user who set the experiment may get different generated code after upgrading. → Accepted: it was experimental, and the diff shows up on the next `generate`.

- The generator's own check is not part of CI, and its result depends on the PostgreSQL 16 minor version and on the server's locale. → It is run by hand, and must give the same result as before this change. The dependency is an older problem and is not fixed here.
