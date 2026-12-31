-- name: Update :exec
UPDATE testing
SET value = CASE $1 WHEN 'hi' THEN 'Hello' WHEN 'bye' THEN 'Goodbye' ELSE value END;
