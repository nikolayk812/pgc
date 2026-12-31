# Design

## Context

With a database, PostgreSQL checks each query first. pgc then analyzes the parsed query itself and combines the two answers. The in-memory mode skips the first part. This change removes that mode and leaves the database path as it is.

## Decisions

### Remove only the mode

The compiler loses the choice between the two modes, and the code that only the in-memory mode reaches. Everything the database path still runs stays, even where its result is no longer used.

Rejected: simplifying that code in the same change. It would make the review larger, and some of it changes generated code. tasks.md lists what is left over.

### Ignore the old options

`analyzer.database` and `strict_function_checks` stay valid, so existing configs still load. `strict_order_by` still has an effect: it decides nullability in some queries, and an error for views in schema files.

### One test run

Every case runs once, with a managed database, under the existing name `base`. Without a PostgreSQL server the whole run fails, even `fmt` and `parse` cases.

- 29 cases ran only without a database, or never. All stay, and tasks.md lists what happens to each. For most, the new expected code still has to be measured.

- One needs PostgreSQL 18, which the local container and CI already use.

- One needs the `vector` extension, which neither has. A small stand-in type replaces it.

Tests move first, while the old mode still exists. After that step, a changed expected file is a mistake.

## Risks / Trade-offs

- **`go test ./...` needs PostgreSQL or Docker.** Without them it fails and says why. If it skipped the cases, a run that checks almost nothing would pass.

- **pg_dump files with `CREATE SCHEMA public` fail in a managed database**, because it already has that schema. Such projects need `database.uri`.

## Follow-ups

The user's direction for all of them: "pgc is clone of sqlc. We should target for compatibility where we can. We can make it better sometimes, but not by adding too much code."

**When unsure, a value is nullable.** Calling a value nullable that never is NULL is a small flaw. Calling one never null that can be NULL makes programs fail.

These two rules can conflict. sqlc calls `sum(price)` never null, for example, and correcting that changes generated types. The user decides this for each follow-up.

After this change, the order is as follows. Each item is a small change of its own, and tasks.md has what we learned from experiments.

**First, simplify the query analyzer.** It should take as much as possible from PostgreSQL's answer to each query, and work out only the rest itself.

1. **Let PostgreSQL's column types win.** Today pgc's own type wins for table and view columns, casts, `coalesce` and every column next to `sqlc.embed`. This is breaking. Whether PostgreSQL's column names win too, which renames fields, is still open.

2. **Name each parameter separately**, with its real nullability. Today, if pgc cannot trace one parameter, the others lose their names and accept NULL. This is decided, and breaking: `Column1 pgtype.Text` becomes `Type string`, and `sqlc.narg` allows NULL.

3. **Nullability of result columns.** Call an expression never null only where that is provable. Then remove pgc's own `ORDER BY` and `GROUP BY` checks; removing them alone would break expressions such as `max(status)`.

   Today pgc calls a function's result never null unless its function list says otherwise. So `percentile_disc` over a text column becomes `string`, and fails when there are no rows. `nullif` becomes `int64`, although it can be NULL.

   Without a database, `any` used to hide this. The user accepts it until this follow-up.

   When pgc's own analysis of a query fails, it uses PostgreSQL's columns with the table's `NOT NULL`. A column from the optional side of an outer join then wrongly becomes never null, such as `b.t` in `FROM foo f LEFT JOIN bar b`.

4. **Remove what is no longer used**: the types and checks that PostgreSQL's answer replaces. It needs the first item.

**Separately, drop `sqlc.slice`.** pgx sends the whole Go slice to `IN ($1)`, which fails. Remove it, or reject it with a hint to use `= ANY`. Keeping its field in the plugin format saves about 2,500 changed lines in `codegen.json`.

**Separately, never hide a crash.** pgc was seen to exit 0 with no output and no files after a panic during analysis. The suspected cause, not confirmed, is that the program ends before the crash is printed.

**Then, read the catalog from PostgreSQL** instead of from the schema files, after the user's migrations have run there. This is a larger change and is not designed yet.
