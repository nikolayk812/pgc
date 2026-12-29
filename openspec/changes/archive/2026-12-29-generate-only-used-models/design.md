# Design

## Context

See proposal.md for the motivation. Today `golang.Generate` (`internal/codegen/golang/gen.go`) builds an `Enum` for every enum and a `Struct` for every table of the schema. Only with `omit_unused_structs: true` does `filterUnusedStructs` drop the ones no query uses.

The user's decisions: `models.go` stays, with only what is needed; used enums stay; queries that return the same full row share a struct; `sqlc.embed` stays; the `omit_unused_structs` behaviour is always on, and the option may be set but is ignored; the usual setup of one query set per models file is what counts; existing users do not break otherwise. The code change stays small and easy to review by hand: new code goes in new files, and existing files get few edits beyond deletions.

## Goals / Non-Goals

**Goals:**

- The models file holds the types the generated code uses, and no others.

**Non-Goals:**

- Changing the request passed to the generators, or what the compiler, the analysis core or `vet` keep in their catalogs.

## Decisions

### 1. The catalog passed to codegen stays as it is (user decision)

An earlier version of this change also trimmed the catalog in the request to the tables and types the queries use. The user removed that: "So like we shouldn't actually minimize like what we pass right now, but we should stop using that. So the code change is minimal. Like I don't like this idea of trimming the catalog. It's unnecessary in this change." Passing less catalog data stays a long-term goal (see the follow-ups). `internal/cmd/shim.go` and the request do not change, so neither do `gen.json` and `vet`.

### 2. The existing usage filter always runs

`filterUnusedStructs` keeps its name and always runs. It works on the finished Go types, so overrides and `LEFT JOIN` rows with their own `Row` struct are already accounted for. It has these gaps today, which matter once it is always on:

| Position | `omit_unused_structs: true` today | Result |
|---|---|---|
| single enum array parameter, `ANY($1::status[])` | looks up `[]Status` | enum dropped, code does not compile |
| enum array field of a params struct | same | same |
| single enum array result column | same | same |
| enum array field of an embedded table | same | same |
| two-dimensional enum array, `[][]Status` | not looked up | same |
| `sqlc.slice` on a nullable enum column, `[]NullStatus` or `[]*Status` | not looked up | same |
| enum inside a generic or map type from an override, `sql.Null[Status]` or `map[string]Status` | looks up the whole expression | same; not fixed, see below |
| plain, nullable and pointer enums, also inside embedded or shared structs | found | correct |

One line at the top of `keep` fixes every row except the generic and map types: `t = trimSliceAndPointerPrefix(t)`, an existing helper that removes all leading `[]` and `*`. The rest of `filterUnusedStructs` and `qualify.go` stay as on `HEAD`. No existing test fails without this line (checked by the developer), so the enum array handling has no test (Decision 7).

This form is the coordinator's choice. An earlier version rewrote `keep`, and the user had that reverted: "I want to revert this part. because I don't understand code change". *Alternative:* a lookup of `"[]"+enum.Name` next to the existing ones. It misses `[]NullStatus`, `[]*Status` and `[][]Status`.

**Accepted limitation (user decision).** The filter does not look inside generic or map types, which only come from overrides. An earlier version did. The user removed that: "sql.Null[Status] - I have no idea what is it? I would never use it. ANY($1::status[]) - seems to make sense", then "revert fix for NullStatus". The generated `NullStatus` type is still handled. The cost: a config with an override such as `sql.Null[Status]` or `map[string]Status` works on `HEAD` by default, and its generated code stops compiling, unless a query also uses the enum directly.

### 3. An empty models file is not written

`generate` in `gen.go` runs the `modelsFile` template only when `ModelsEmitEnabled()` and there is at least one enum or struct. `ProcessResult` already routes the file only when it is in the response. Query files import the models package only when they use it, so nothing refers to a missing file.

### 4. Each query set is filtered on its own (user decision)

An earlier version kept every type in a models file that several query sets share. The user removed that: "I think we should optimize for this setup. So if we can kind of minimize the code to avoid these models shared files, then we should go that way. Then we can add like to do somewhere. Like I say, hey, by the way, if like the configuration is done differently, then we might have an issue. But I think it makes sense like to optimize here and say, okay, this is like the setup. We have like a single models go, and like we just kind of we don't generate what we don't use."

"The setup" is one query set with many query files and one `models.go`.

**Accepted limitation.** Query sets are generated separately, and one cannot see what another needs. When several use one models file, it lacks the types that only another set uses, and the code may not compile. This concerns query sets with:

- `output_models_emit: false`, which import the package another set writes
- the same `output_models_import`
- the same output path, where the last writer also decides which types the file holds

To avoid it, use one query set, or add a query that uses the type to the set that writes the file. With the same output path, every one of the sets needs such a query, because generation is parallel and any of them can write last. A TODO in `Generate` names the limitation, and `docs/howto/structs.md` also says how to avoid it. `output_models_shared/postgresql` still works, because its `primary` set uses every type that `replica` needs.

### 5. `omit_unused_structs` stays in `Options` and the JSON schema, unread

`OmitUnusedStructs` gets a comment in the style of `SqlDriver`: accepted, no effect. `v_two.json` keeps the key. `warnDeprecatedGoOptions` does not mention it, since the user asked only that it be ignored.

### 6. Name conflicts are checked on what is generated

`validate` runs after the filter, so an unused type normally causes no conflict any more. The filter matches Go names, not database objects: an unused enum `foo` is kept when a used struct is called `Foo` or `NullFoo`, and an unused table struct `Foo` is kept when the generated code uses an enum type `Foo`. Such a conflict still fails, as on `HEAD`. `duplicate_go_names/enum` and `null_enum` are of this kind and pass with their inputs unchanged. Configs that failed because of an unused type can start to work; none starts to fail.

`duplicate_go_names/query_constant` loses its error, because its only query does not use the enum. Its query has to use it.

### 7. No new end-to-end cases (user decision)

The user decided this after seeing the first version of the tests: "I don't want you to add like new test, end-to-end test for this change. Just use like existing tests and only change them if you really need." What stays is the regenerated goldens and one changed query, in `duplicate_go_names/query_constant`. The cost:

- About 35 existing cases checked a schema or config feature only through `models.go`, which they no longer write or which lost the type. They still check that the input is accepted, but not the resulting types. They cover most `ddl_alter_table_*`, `ddl_alter_type_*` and `ddl_create_table*` cases, `comment_on` and `ddl_comment` (comments on types), `enum_ordering`, `inflection`, `datatype`, `output_file_names` (the models file name), and several `overrides*` cases.
- These behaviours of this change have no case of their own: enum arrays in parameters, results and embedded tables (Decision 2); types unused after overrides or a `LEFT JOIN`; `omit_unused_structs: false`; an unused type that no longer causes a name conflict.

The specs describe those behaviours without naming a case directory.

### Layers and contexts

- Config, JSON schema, engine, AST, catalog, analysis core and compiler: no change.
- `base` and `managed-db` generate identical code. In `core` (opt-in), the set of failing cases must not grow.

## Assumptions made in the user's absence

This is not a user decision and can be changed later:

- **No models file when it would be empty.** This reads "only if needed" literally. Alternative: always write the file, with only a package clause.

## Risks / Trade-offs

- [Several query sets use one models file] → It may lack types, and the code may not compile. Accepted by the user (Decision 4).
- [Hand-written code uses a table struct or enum that no query uses] → It stops compiling. This is the break the user chose. The docs list what keeps a type: a query that uses the enum, returns the full row, or names the table in `sqlc.embed`.
- [An old `models.go` stays on disk when it is no longer written, and `sqlc diff` does not report it] → It still compiles in most packages. The docs say to delete it.
- [An override names a generated type of the same package, for example `go_type: {type: "Status"}` on a text column] → Handled: the filter matches the name and keeps the type. Two forms break. Inside a generic or map type such as `map[string]Status` the name is not seen, which the user accepted (Decision 2). And when the override names a table struct with an enum field that no query uses, the struct is kept but the enum is not, and the code does not compile. `omit_unused_structs: true` has the same limit today.
- [An override in one query set imports a type from another query set's package, for example `go_type` with `import: ".../one"` and `type: "Status"`] → That other set is generated without seeing the override. If none of its queries needs the type, it is dropped and the importing code does not compile. It is not handled in code. The fix is a query in the other set that uses the type.
- [A models package is imported by a different sqlc config, or by one in another repository] → pgc cannot see it, so the package shrinks to what its own config needs.
- [About 35 cases lose their check of a schema or config feature, and some new behaviours have no case] → Accepted by the user (Decision 7). A regression there would not fail a test.

## Migration Plan

Regenerate, delete a `models.go` that is no longer written, and fix hand-written references to removed types. Going back means going back to the previous binary; no data is involved.

## Possible follow-ups (user to decide)

- The user's long-term goal is to pass as little catalog data as possible to the Go generator. A first step is to leave out `pg_catalog` and `information_schema`. `gen.json` stays for now, and may be dropped later if it gets in the way.
- Generate one row struct per query instead of sharing structs, so that the Go generator needs less of the catalog. Not decided. `sqlc.embed` structs and enum values would need another source.
- Restore the lost checks with queries that use the types, or add cases for the new behaviours (Decision 7).
- Collect the used types of all query sets and write the models file once. This would lift the limitation of Decision 4.
- Quote names like `x-venues` in `QuoteIdent` (`internal/engine/postgresql/reserved.go`). It quotes only keywords and mixed case, so `sqlc fmt` writes such a name without quotes. The same happens on `HEAD`.
- Accept a schema-qualified table in `sqlc.embed`. `sqlc.embed(foo.bar)` fails with `relation "foobar" does not exist`, also on `HEAD`; an alias works.
- Fix `ProcessResult` (`internal/cmd/generate.go`), so that a models file goes to `output_models_path` also when `output_models_file_name` has no `.go`.
