-- name: CreateActivity :one
INSERT INTO activities (organisation_id, name, description, min_instructors, preferred_instructors, max_participants, stations_count)
VALUES ($1, $2, $3, $4, $5, $6, $7)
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
    max_participants = $6,
    stations_count = $7
WHERE id = $1
RETURNING *;

-- name: ListActivitiesBySite :many
SELECT a.id, a.name, a.description
FROM activities a
JOIN activity_sites ast ON ast.activity_id = a.id
WHERE ast.site_id = $1
ORDER BY a.name;

-- name: ListSitesForActivity :many
SELECT s.*
FROM sites s
JOIN activity_sites ast ON ast.site_id = s.id
WHERE ast.activity_id = $1
ORDER BY s.name;

-- name: AddActivitySite :exec
INSERT INTO activity_sites (activity_id, site_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: RemoveActivitySite :exec
DELETE FROM activity_sites WHERE activity_id = $1 AND site_id = $2;
