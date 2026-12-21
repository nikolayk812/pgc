# Spec Delta

## MODIFIED Requirements

### Requirement: Recording indexes changes no other output
Apart from a named `DROP INDEX` in a query file, recording indexes SHALL NOT change generated code (nullability included), the plugin request, errors, or `analyze` output, nor `vet` output unless a package lists a `pgc/index/` rule. No new error is raised. `sqlc fmt` keeps a `DROP INDEX` as written and formats the statement after it. `sqlc parse` (beta) also prints `DROP INDEX`, `CREATE TABLE` constraints, `AddConstraint` subcommands and an `AddColumn` constraint.

#### Scenario: Existing cases are unchanged
- **WHEN** `go test ./internal/endtoend -run 'TestReplay/base'` and `go test ./internal/endtoend -run TestFormat` run after the change
- **THEN** every existing case passes against its committed golden output, and no existing golden file is modified, including `primary_key_later`, `pg_dump`, `ddl_alter_table_index`, `ddl_alter_table_drop_constraint`, `ddl_create_table_include`, `ddl_create_table_like` and `codegen_json`
