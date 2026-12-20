-- name: GetUser :one
SELECT id, email FROM users WHERE email = $1;

-- name: DropEmailIndex :exec
DROP INDEX users_email_idx;

DROP INDEX IF EXISTS users_name_idx;

-- name: RenameEmailIndex :exec
ALTER INDEX users_email_idx RENAME TO users_mail_idx;

-- name: RenamePkey :exec
ALTER TABLE users RENAME CONSTRAINT users_pkey TO users_pk;

-- name: CommentEmailIndex :exec
COMMENT ON INDEX users_email_idx IS 'lookup';
