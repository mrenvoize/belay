-- name: CreateInstructor :one
INSERT INTO instructors (
    organisation_id, name, email, phone, telegram_chat_id, notification_channel
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetInstructor :one
SELECT * FROM instructors WHERE id = $1;

-- name: GetInstructorByEmail :one
SELECT * FROM instructors WHERE email = $1;

-- name: ListInstructors :many
SELECT * FROM instructors
WHERE organisation_id = $1
  AND ($2::boolean IS NULL OR active = $2)
ORDER BY name;

-- name: UpdateInstructor :one
UPDATE instructors
SET name = $2,
    email = $3,
    phone = $4,
    telegram_chat_id = $5,
    notification_channel = $6
WHERE id = $1
RETURNING *;

-- name: DeactivateInstructor :one
UPDATE instructors SET active = false WHERE id = $1 RETURNING *;

-- name: UpsertQualification :one
INSERT INTO instructor_qualifications (instructor_id, activity_id, level, qualified_at, expires_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (instructor_id, activity_id)
DO UPDATE SET level = EXCLUDED.level, qualified_at = EXCLUDED.qualified_at, expires_at = EXCLUDED.expires_at
RETURNING *;

-- name: GetQualificationsByInstructor :many
SELECT iq.*, a.name AS activity_name
FROM instructor_qualifications iq
JOIN activities a ON a.id = iq.activity_id
WHERE iq.instructor_id = $1;

-- name: GetQualificationsByActivity :many
SELECT iq.*, i.name AS instructor_name
FROM instructor_qualifications iq
JOIN instructors i ON i.id = iq.instructor_id
WHERE iq.activity_id = $1 AND i.active = true;

-- name: GetQualifiedInstructorsForActivities :many
SELECT DISTINCT i.*
FROM instructors i
JOIN instructor_qualifications iq ON iq.instructor_id = i.id
WHERE iq.activity_id = ANY($1::uuid[])
  AND i.active = true
  AND i.organisation_id = $2;

-- name: DeleteQualification :exec
DELETE FROM instructor_qualifications WHERE instructor_id = $1 AND activity_id = $2;

-- name: GetInstructorQualificationForActivity :one
SELECT * FROM instructor_qualifications
WHERE instructor_id = $1 AND activity_id = $2;

-- name: AddInstructorActivitySite :exec
INSERT INTO instructor_activity_sites (instructor_id, activity_id, site_id)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: RemoveInstructorActivitySite :exec
DELETE FROM instructor_activity_sites
WHERE instructor_id = $1 AND activity_id = $2 AND site_id = $3;

-- name: ListInstructorActivitySites :many
SELECT ias.activity_id, ias.site_id, s.name AS site_name, a.name AS activity_name
FROM instructor_activity_sites ias
JOIN sites s ON s.id = ias.site_id
JOIN activities a ON a.id = ias.activity_id
WHERE ias.instructor_id = $1
ORDER BY a.name, s.name;

-- name: GetQualifiedInstructorsForActivityAtSite :many
SELECT DISTINCT i.*
FROM instructors i
JOIN instructor_qualifications iq ON iq.instructor_id = i.id
WHERE iq.activity_id = ANY($1::uuid[])
  AND i.active = true
  AND i.organisation_id = $2
  AND (
    iq.level = 'training'
    OR EXISTS (
      SELECT 1 FROM instructor_activity_sites ias
      WHERE ias.instructor_id = i.id
        AND ias.activity_id = iq.activity_id
        AND ias.site_id = $3
    )
  );

-- name: GetQualificationsForEnquiryRespondents :many
-- Returns qualifications for all instructors who responded 'available' to this enquiry.
SELECT iq.*
FROM instructor_qualifications iq
WHERE iq.instructor_id = ANY(
    SELECT ap.instructor_id
    FROM availability_responses ar
    JOIN availability_polls ap ON ap.id = ar.poll_id
    WHERE ap.enquiry_id = $1
      AND ar.response = 'available'
);
