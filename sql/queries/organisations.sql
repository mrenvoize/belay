-- name: CreateOrganisation :one
INSERT INTO organisations (name, slug, timezone)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetOrganisation :one
SELECT * FROM organisations WHERE id = $1;

-- name: GetOrganisationBySlug :one
SELECT * FROM organisations WHERE slug = $1;

-- name: GetFirstOrganisation :one
SELECT * FROM organisations ORDER BY created_at LIMIT 1;

-- name: UpdateOrganisationSettings :one
UPDATE organisations
SET auto_canvassing        = $2,
    enquiry_form_info      = $3,
    notify_on_staffable    = $4,
    notify_on_poll_expiry  = $5,
    terms_url              = $6
WHERE id = $1
RETURNING *;
