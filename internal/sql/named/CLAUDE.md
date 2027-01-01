# Named Parameters Package - Claude Code Guide

This package models a query's parameters: their names and their nullability.

It no longer knows anything about sqlc's *syntax*. `sqlc.arg()`, `sqlc.narg()`
and `@name` are rewritten to native placeholders by
`internal/sql/preprocess` before any engine parser runs, and that package builds
the `ParamSet` while it rewrites.

## Param

A `Param` carries the user-facing name plus a nullability that combines what was
inferred from the schema with what the user asked for:

- `NewParam(name)` — unspecified nullability, from `sqlc.arg()` or `@name`
- `NewUserNullableParam(name)` — from `sqlc.narg()`, always nullable
- `NewInferredParam(name, notNull)` — what the compiler inferred

A user-specified nullability outranks an inferred one. `mergeParam` ORs the
nullability bits together, so the order the two sources arrive in does not
matter.

## ParamSet

`ParamSet` maps placeholder numbers to `Param` values for a single statement.

```go
ps := named.NewParamSet(numbersAlreadyUsed, hasNamedSupport)
n := ps.Add(named.NewParam("author_id")) // returns the placeholder number
```

The preprocessor always passes `true` for `hasNamedSupport`, so repeated uses of
a name share a number.

The compiler reads the set back with:

- `NameFor(number)` — the user-facing name for a placeholder
- `FetchMerge(number, inferred)` — the merged param and whether it was named
