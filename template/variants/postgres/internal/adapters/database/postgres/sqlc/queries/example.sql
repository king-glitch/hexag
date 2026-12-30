-- name: CreateExample :one
INSERT INTO example (name, created_at, updated_at)
VALUES (sqlc.arg('name'), sqlc.arg('at'), sqlc.arg('at'))
RETURNING *;

-- name: GetExample :one
SELECT * FROM example WHERE id = sqlc.arg('id');
