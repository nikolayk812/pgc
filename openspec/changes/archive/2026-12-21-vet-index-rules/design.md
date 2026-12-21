# Design

## Context

- `vet` (`internal/cmd/vet.go`) compiles each `sql[]` package, then runs every rule listed in its `rules` on each query. A rule is a CEL program, or the built-in `sqlc/db-prepare`.
- The compiler's result already holds what an index check needs: `result.Catalog` (tables with `Indexes`) and `result.Queries[i].RawStmt` (the parsed statement). CEL sees neither.
- A view, a materialized view and a `CREATE TABLE AS` table are all stored as `catalog.Table`, with nothing to tell them apart.

The motivation is in proposal.md, the behaviour in `specs/vet-index-conventions/spec.md`.

## Goals / Non-Goals

**Goals:**
- One rule for the simplest queries, in little code, with no false alarm that a simple check can avoid.
- A place where the next index rule is added without touching `vet.go`.

**Non-Goals:**
- The query shapes under "Not covered yet".

## Decisions

D1 to D4, D13 and D14 were settled by the user and are not reopened. D5 to D7 are defaults the user can override. The missing numbers belonged to the earlier, larger version.

**D1. Each index rule is separate, with its own name (user).** This change ships `pgc/index/leading-column` and the rule list in `internal/vetrule`. The list is what lets a later rule be added without a line in `vet.go`.

**D2. One match is enough (user).** `WHERE a = $1 AND b = $2` passes when `a` or `b` is the first key of an index.

**D3. On/off only (user).** A rule runs where `sql[].rules` lists it, any finding fails `vet`, and `@sqlc-vet-disable` silences it per query. There is no severity or confidence setting. A user who does not want a heuristic rule does not list it.

**D4. Go, never CEL (user).** Every `pgc/index/` rule, present and future, is written in Go in `internal/vetrule`. CEL cannot see the catalog or the parsed statement, and its fixed message cannot name the table and column. Users' own CEL rules keep working as they do.

**D5. When unsure, stay silent.** The WHERE is either fully understood or ignored: one condition that is not `column = value`, or one column the table does not have (such as `ctid`), silences the whole query. So `id = ANY($1) AND genre = $2` reports nothing, although `genre` has no index: the first condition may already use one, and v1 does not judge it. The same goes for ranges and sub-selects next to an `=`.

**D6. Any index that is not partial counts, whatever its method.** The rule compares only the index's first key with the column. A btree is the normal case. A hash index also serves `=`, so it must not cause a report. GIN, BRIN and the rest are treated the same, which needs no list of methods and can only make the rule quieter. A partial index does not count, because it covers only some rows. An index on an expression has no column as its key, so it never matches.

**D7. A plain list, no `init`.** `vetrule.All()` returns a literal slice, so the list of rules can be read in one place.

**D13. No wildcard (user).** `sql[].rules` accepts no `pgc/index/*`. A wildcard would switch on every heuristic rule added later and fail users' CI on upgrade.

**D14. No index rule supports views (user).** Every `pgc/index/` rule skips views of any kind, materialized ones included, even when a materialized view has indexes. `catalog.Table.View` marks them. The skip is in `lookupTable`, which later index rules use as well.

## Not covered yet

The rule is silent about these. Each becomes its own later OpenSpec change:
- joins, several FROM items, `UPDATE ... FROM` and `DELETE ... USING`
- nested queries: sub-selects, CTEs and any statement with a WITH clause, set operations, `INSERT ... SELECT`
- `OR`
- `IN`, `= ANY` and an exact treatment of index methods such as hash. The user has settled that `= ANY(ARRAY[...])` will not count as an equality filter

A working, tested version of all of them is saved as a patch outside the repository, `../pgc-vet-index-rules-full.patch`, made against commit `e76160c`.

## Layers, in build order

- **Config, engine parser/converter, compiler, codegen:** no change.
- **AST:** `internal/sql/ast/object_type.go` has the constant `ObjectTypeMatView ObjectType = 24`, the parser's number for a materialized view.
- **Catalog (`internal/sql/catalog`):** `Table.View bool`. `createView` sets it, and `createTableAs` sets it when `stmt.Relkind == ast.ObjectTypeMatView`. `internal/core` is untouched.
- **`internal/vetrule` (new):**
  - `registry.go`: `Query{Catalog, Stmt}`, `Rule{Name, Check}`, `All() []Rule`
  - `leading_column.go`:

    | Function | Job |
    |---|---|
    | `leadingColumn(Query) []string` | the rule: one message per column, in WHERE order |
    | `singleTable(ast.Node) (*ast.RangeVar, ast.Node)` | the only table and the WHERE, or nil |
    | `lookupTable(*catalog.Catalog, *ast.RangeVar) *catalog.Table` | the catalog table, or nil when index rules skip it |
    | `equalityColumns(ast.Node) ([]string, bool)` | the columns of an AND of `column = value`, false for anything else |
    | `isValue`, `hasColumn`, `leadsIndex`, `items` | small helpers |

  With one table in scope, the last name part of a column reference is the column, so `genre`, `b.genre` and `public.books.genre` need no scope resolution.
- **Command (`internal/cmd/vet.go`):** `rule` has `Builtin func(vetrule.Query) []string`. `Vet` adds one entry per `vetrule.All()` before it reads the CEL rules, so a CEL rule cannot take a built-in name. `checkSQL` runs `Builtin` and prints each message.
- **Docs:** a section in `docs/howto/vet.md`.

## TestReplay contexts

`base`, `managed-db` and `core` give the same stderr, so no case sets `"contexts"`. `vet` reads its config and builds its compiler without the hooks those contexts use, so it never sees a managed database or the analysis core. `TestFormat` also runs over the new query files.

A CEL rule named like a built-in rule is rejected by the existing duplicate-name error. `Vet` returns that error without writing it to `Options.Stderr`, so no case can pin it. A task checks it by hand.

## Risks / Trade-offs

- [The rule misses unindexed filters in the shapes it does not cover] → Accepted for v1. The docs say what is checked.
- [A small table, or a deliberately unindexed column, is reported] → Disable the rule for the query, or do not list it.
- [Indexes PostgreSQL creates by itself are not in the catalog, so their columns are reported: those copied by `LIKE ... INCLUDING INDEXES` or `INCLUDING ALL`, those a partition gets from its parent, and those of EXCLUDE constraints] → The docs say so. Disable the rule for those queries.
