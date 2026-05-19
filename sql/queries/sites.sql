-- name: CreateSite :one
INSERT INTO sites (organisation_id, name, address)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetSite :one
SELECT * FROM sites WHERE id = $1;

-- name: ListSites :many
SELECT * FROM sites WHERE organisation_id = $1 ORDER BY name;

-- name: UpdateSite :one
UPDATE sites SET name = $2, address = $3 WHERE id = $1 RETURNING *;

-- name: DeleteSite :exec
DELETE FROM sites WHERE id = $1;

-- name: ListSitesPublic :many
SELECT id, name FROM sites WHERE organisation_id = $1 ORDER BY name;
