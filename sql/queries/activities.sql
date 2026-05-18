-- name: CreateActivity :one
INSERT INTO activities (organisation_id, name, description, min_instructors, preferred_instructors, max_participants)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetActivity :one
SELECT * FROM activities WHERE id = $1;

-- name: ListActivities :many
SELECT * FROM activities WHERE organisation_id = $1 ORDER BY name;

-- name: ListActivitiesPublic :many
SELECT id, name, description FROM activities WHERE organisation_id = $1 ORDER BY name;

-- name: UpdateActivity :one
UPDATE activities
SET name = $2,
    description = $3,
    min_instructors = $4,
    preferred_instructors = $5,
    max_participants = $6
WHERE id = $1
RETURNING *;
