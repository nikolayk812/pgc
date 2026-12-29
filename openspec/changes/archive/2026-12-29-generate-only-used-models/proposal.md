# Proposal

## Why

pgc writes every table and every enum of the schema to `models.go`, whether a query uses them or not. The user never uses most of them, because each query gets its own params and row types. The generator should stop writing types that no query needs, with a small code change and without breaking existing users otherwise.

## What Changes

- **BREAKING** `models.go` holds only the types the query set's queries need:
  - enums used by a parameter, a result column or a field of a kept struct
  - structs of tables whose full row a query returns; queries returning the same full row keep sharing one struct
  - structs of tables named in `sqlc.embed`

  Unused table structs and enums disappear from the generated code. The user chose this break. Hand-written code that refers to such a type stops compiling.
- **BREAKING** When no query needs such a type, `models.go` is not written. sqlc does not delete a file from an earlier run, so users remove it by hand.
- Types that are kept do not change: same file, names, fields, tags, comments, enum constants and helper methods. No other generated file changes.
- `omit_unused_structs` still loads, as `true` or `false`, and is ignored. Its behaviour is always on and cannot be turned off. No warning is printed.
- Enum array types (`[]Status`) are recognised as used. With `omit_unused_structs: true` the enum was dropped in some positions, and the generated code did not compile.
- **BREAKING** Each query set's models file holds only the types its own queries need. When several query sets of a config use one models file, a type that only another set needs is missing, and the code may not compile. The user accepted this, to optimise for the usual setup: one query set with many query files and one `models.go`.
- **BREAKING** An enum that is named only inside a generic or map type of an override, such as `sql.Null[Status]` or `map[string]Status`, does not count as used. It is dropped and the generated code does not compile, unless a query also uses the enum directly. The user accepted this.
- A name conflict with an unused type is no longer an error, unless that type has the Go name of a used type.

### Out of scope

- The catalog data passed from the compiler to the generators. The user decided to leave it as it is in this change.
- The other models options: `output_models_file_name`, `output_models_path`, `output_models_package`, `output_models_import`, `output_models_emit`, `emit_enum_valid_method`, `emit_all_enum_values`, `emit_exact_table_names` and `inflection_exclude_table_names`. They keep their meaning and apply to the types that are generated.

## Capabilities

### New Capabilities

- `go-models-file`: which enums and table structs the Go generator writes to the models file, when it writes the file at all, and what `omit_unused_structs` means.

### Modified Capabilities

- `go-driver-support`: two scenarios list a `models.go` that is no longer written, because their queries need no shared type.
- `catalog-indexes`: the index DDL scenario lists a `go/models.go` that is no longer written, for the same reason.

## Impact

- Code: small edits in `internal/codegen/golang/gen.go` and a comment in `internal/codegen/golang/opts/options.go`. No new file.
- Goldens: of the 326 committed models files in the end-to-end corpus, 226 are no longer written, 23 shrink and 77 are unchanged. `diff_output/stderr.txt` loses one hunk. In `examples/`, only `jets` shrinks.
- Tests: no new end-to-end cases, by the user's decision. One existing case, `duplicate_go_names/query_constant`, needs an input change. About 35 cases checked a schema or config feature only through `models.go` and lose that check (see design.md).
- Docs: `docs/reference/config.md` and `docs/howto/structs.md`.
- No dependency changes.
