# Spec Delta

## MODIFIED Requirements

### Requirement: Third-party sqlc-dev modules are untouched
Dependencies published under the `github.com/sqlc-dev/` organization other than the sqlc module itself SHALL keep their paths and versions while the repository still uses them. The parser modules that only the removed engines imported (`github.com/sqlc-dev/darkwing`, `github.com/sqlc-dev/doubleclick`, `github.com/sqlc-dev/marino`, `github.com/sqlc-dev/meyer`, `github.com/sqlc-dev/teesql` and `github.com/sqlc-dev/zetajones`) SHALL no longer be required by any module.

#### Scenario: sqlc-testdata dependency is kept
- **WHEN** `internal/endtoend/testdata/go.mod` is read
- **THEN** it still requires `github.com/sqlc-dev/sqlc-testdata v1.0.0`

#### Scenario: Other sqlc-dev modules are kept
- **WHEN** the repository is searched for `github.com/sqlc-dev/pqtype`, `github.com/sqlc-dev/oliphant` and the other `sqlc-dev` dependencies that are still imported
- **THEN** each one that appears keeps the path and version it had before the change

#### Scenario: Parser modules of removed engines are gone
- **WHEN** the `go.mod` and `go.sum` files of the root, `examples`, `internal/goldeneye` and `internal/endtoend/testdata` modules are searched for `sqlc-dev/darkwing`, `sqlc-dev/doubleclick`, `sqlc-dev/marino`, `sqlc-dev/meyer`, `sqlc-dev/teesql` and `sqlc-dev/zetajones`
- **THEN** there are no matches
