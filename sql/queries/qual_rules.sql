-- name: GetQualRulesForActivity :many
SELECT * FROM activity_qualification_rules WHERE activity_id = $1 ORDER BY qualification_level;

-- name: GetQualRulesForActivities :many
SELECT * FROM activity_qualification_rules WHERE activity_id = ANY($1::uuid[]) ORDER BY activity_id, qualification_level;

-- name: UpsertQualRule :one
INSERT INTO activity_qualification_rules (activity_id, qualification_level, direct_stations, max_supervised_trainees)
VALUES ($1, $2, $3, $4)
ON CONFLICT (activity_id, qualification_level)
DO UPDATE SET
    direct_stations         = EXCLUDED.direct_stations,
    max_supervised_trainees = EXCLUDED.max_supervised_trainees
RETURNING *;

-- name: DeleteQualRule :exec
DELETE FROM activity_qualification_rules WHERE activity_id = $1 AND qualification_level = $2;
