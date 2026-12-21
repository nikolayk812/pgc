-- name: GetByLabelUnlisted :one
SELECT id FROM tags WHERE label = $1;
