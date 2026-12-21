-- name: GetByLabel :one
SELECT id FROM tags WHERE label = $1;

-- name: GetByLabelAllowed :one
-- @sqlc-vet-disable pgc/index/leading-column
SELECT id FROM tags WHERE label = $1;

-- name: GetByLabelAllDisabled :one
-- @sqlc-vet-disable
SELECT id FROM tags WHERE label = $1;
