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
