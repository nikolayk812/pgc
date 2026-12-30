# vet-index-conventions Specification

## Purpose

Built-in `vet` rules under `pgc/index/` check each query against the indexes the catalog records for its tables, so that a convention such as "an equality filter is served by an index" fails `vet` instead of a production scan. Each sub-rule is switched on or off by name, like every other vet rule.

## Requirements

### Requirement: Index rules run only where listed
A `pgc/index/<subrule>` rule SHALL run for a `sql[]` package only when its `rules` lists the full name; there is no wildcard. The rule opens no database connection, though `vet` itself needs one to analyze queries. Each finding prints one stderr line and makes `vet` exit 1. `-- @sqlc-vet-disable <name>` on a query, or a bare `-- @sqlc-vet-disable`, SHALL silence it for that query. There is no severity, warning level or confidence setting.

#### Scenario: Listed, disabled and unlisted
- **WHEN** `sqlc vet` runs in `vet_index_leading_column_disable/`. Its `sqlc.yaml` (version 2) has two PostgreSQL packages on `schema.sql`, which holds `CREATE TABLE tags (id bigint PRIMARY KEY, label text NOT NULL);`:
  - package one reads `query.sql` and lists `rules: [pgc/index/leading-column]`. Its queries:
    - `-- name: GetByLabel :one` / `SELECT id FROM tags WHERE label = $1;`
    - `-- name: GetByLabelAllowed :one` / `-- @sqlc-vet-disable pgc/index/leading-column` / the same SELECT
    - `-- name: GetByLabelAllDisabled :one` / `-- @sqlc-vet-disable` / the same SELECT
  - package two reads `unlisted.sql`, lists no `rules`, and holds `-- name: GetByLabelUnlisted :one` / the same SELECT
- **THEN** `vet` exits 1, and stderr is exactly:
  ```
  query.sql: GetByLabel: pgc/index/leading-column: tags.label is filtered by equality but no index on tags has label as its leading key
  ```

### Requirement: leading-column reports an unindexed equality filter
`pgc/index/leading-column` SHALL check a top-level SELECT, UPDATE or DELETE on exactly one table whose WHERE is only `column = value` conditions, in either order, joined by AND. A value is a parameter or a literal, optionally cast. When no non-partial index has any of the columns as its first key, it SHALL report each column. PRIMARY KEY and UNIQUE constraints count as indexes. The table is named as the query writes it, with its schema if given.

#### Scenario: Leading keys and statement kinds
- **WHEN** `sqlc vet` runs in `vet_index_leading_column/`, a version 2 PostgreSQL package listing `rules: [pgc/index/leading-column]`, with this `schema.sql`:
  ```sql
  CREATE TABLE books (id bigint PRIMARY KEY, isbn text NOT NULL UNIQUE, author_id bigint NOT NULL, title text NOT NULL, genre text NOT NULL, shelf text NOT NULL);
  CREATE INDEX books_author_id_title_idx ON books (author_id, title);
  CREATE INDEX books_genre_new_idx ON books (genre) WHERE id > 1000;
  CREATE INDEX books_shelf_hash ON books USING HASH (shelf);
  CREATE TABLE authors (id bigint PRIMARY KEY, name text NOT NULL);
  CREATE TABLE book_copies AS SELECT id, title FROM books;
  CREATE VIEW poems AS SELECT id, title FROM books WHERE genre = 'poetry';
  CREATE MATERIALIZED VIEW book_titles AS SELECT id, title FROM books;
  CREATE SCHEMA archive;
  CREATE TABLE archive.books (id bigint PRIMARY KEY, title text NOT NULL);
  ```
  and a `query.sql` that starts with:
  ```sql
  -- name: ListByTitle :many
  SELECT id FROM books WHERE title = $1;

  -- name: ListByGenre :many
  SELECT b.id FROM books b WHERE b.genre = $1::text;

  -- name: ListByTitleAndGenre :many
  SELECT id FROM books WHERE title = 'Emma' AND $1 = genre;

  -- name: UpdateByTitle :exec
  UPDATE books SET genre = $1 WHERE title = $2;

  -- name: DeleteByTitle :exec
  DELETE FROM books WHERE title = $1;

  -- name: ListArchived :many
  SELECT id FROM archive.books WHERE title = $1;

  -- name: ListCopies :many
  SELECT id FROM book_copies WHERE title = $1;

  -- name: GetByID :one
  SELECT title FROM books WHERE id = $1;

  -- name: GetByISBN :one
  SELECT title FROM books WHERE isbn = $1;

  -- name: ListByAuthorAndGenre :many
  SELECT id FROM books WHERE author_id = $1 AND genre = $2;
  ```
- **THEN** `vet` exits 1, and stderr is exactly:
  ```
  query.sql: ListByTitle: pgc/index/leading-column: books.title is filtered by equality but no index on books has title as its leading key
  query.sql: ListByGenre: pgc/index/leading-column: books.genre is filtered by equality but no index on books has genre as its leading key
  query.sql: ListByTitleAndGenre: pgc/index/leading-column: books.title is filtered by equality but no index on books has title as its leading key
  query.sql: ListByTitleAndGenre: pgc/index/leading-column: books.genre is filtered by equality but no index on books has genre as its leading key
  query.sql: UpdateByTitle: pgc/index/leading-column: books.title is filtered by equality but no index on books has title as its leading key
  query.sql: DeleteByTitle: pgc/index/leading-column: books.title is filtered by equality but no index on books has title as its leading key
  query.sql: ListArchived: pgc/index/leading-column: archive.books.title is filtered by equality but no index on archive.books has title as its leading key
  query.sql: ListCopies: pgc/index/leading-column: book_copies.title is filtered by equality but no index on book_copies has title as its leading key
  ```

### Requirement: leading-column stays silent about everything else
`pgc/index/leading-column` SHALL report nothing for any other statement: several FROM items or a join, UPDATE ... FROM, DELETE ... USING, a WITH clause, a set operation, INSERT ... SELECT, no WHERE, or a WHERE with any other condition (OR, NOT, `IN`, `= ANY`, a range, a sub-select, an expression on the column, a system column such as `ctid`). It does not look inside sub-selects. A column that leads an index the catalog records, of any method such as hash, is not reported.

#### Scenario: Silent statements
- **WHEN** `sqlc vet` runs in `vet_index_leading_column/`, and its `query.sql` goes on, after the queries of "Leading keys and statement kinds", with:
  ```sql
  -- name: ListByShelf :many
  SELECT id FROM books WHERE shelf = $1;

  -- name: NoWhere :many
  SELECT id FROM books;

  -- name: Or :many
  SELECT id FROM books WHERE title = $1 OR genre = $2;

  -- name: AnyAndEqual :many
  SELECT id FROM books WHERE id = ANY($1::bigint[]) AND genre = $2;

  -- name: Join :many
  SELECT b.id FROM books b JOIN authors a ON a.id = b.author_id WHERE a.name = $1;

  -- name: UpdateFrom :exec
  UPDATE books SET genre = $1 FROM authors WHERE title = $2;

  -- name: DeleteUsing :exec
  DELETE FROM books USING authors WHERE title = $1;

  -- name: SubSelect :many
  SELECT id FROM books WHERE author_id IN (SELECT id FROM authors WHERE name = $1);

  -- name: With :many
  WITH books AS (SELECT id, title FROM archive.books) SELECT id FROM books WHERE title = 'Emma';

  -- name: Union :many
  SELECT id FROM books WHERE title = $1 UNION SELECT id FROM authors WHERE name = $2;

  -- name: InsertSelect :exec
  INSERT INTO authors (id, name) SELECT b.id, b.title FROM books b WHERE b.genre = $1;

  -- name: ViewFilter :many
  SELECT id FROM poems WHERE title = $1;

  -- name: MatviewFilter :many
  SELECT id FROM book_titles WHERE title = $1;
  ```
- **THEN** none of these queries adds a line: stderr is exactly the one of "Leading keys and statement kinds"

### Requirement: Index rules skip views and unknown tables
Every `pgc/index/` rule SHALL skip views and materialized views, whether or not a materialized view has indexes. It SHALL also skip tables in `pg_*` schemas and `information_schema`, tables the catalog does not hold, and a table whose alias renames its columns. A `CREATE TABLE AS` table is not a view and SHALL be checked like any table.

#### Scenario: Views and CREATE TABLE AS
- **WHEN** `sqlc vet` runs in `vet_index_leading_column/`, where `ViewFilter` filters the view `poems`, `MatviewFilter` the materialized view `book_titles`, and `ListCopies` the `CREATE TABLE AS` table `book_copies`, each by `title = $1`
- **THEN** stderr has no line for `ViewFilter` or `MatviewFilter`, and one line for `ListCopies`
