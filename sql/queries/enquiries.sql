-- name: CreateEnquiry :one
INSERT INTO enquiries (
    organisation_id, contact_name, contact_email, contact_phone,
    group_name, participant_count, requested_date, preferred_time,
    date_flexible, notes, section, site_id,
    organisation_type, end_date, end_time
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
    $13, $14, $15
) RETURNING *;

-- name: GetEnquiry :one
SELECT * FROM enquiries WHERE id = $1;

-- name: ListEnquiries :many
SELECT * FROM enquiries
WHERE organisation_id = $1
  AND ($2::text = '' OR status = $2::text)
ORDER BY created_at DESC;

-- name: UpdateEnquiryStatus :one
UPDATE enquiries
SET status = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: AddEnquiryActivity :one
INSERT INTO enquiry_activities (
    enquiry_id, activity_id, site_id, start_time, end_time, participant_count
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: UpdateEnquiryActivity :one
UPDATE enquiry_activities
SET site_id          = $2,
    start_time       = $3,
    end_time         = $4,
    participant_count = $5
WHERE id = $1
RETURNING *;

-- name: DeleteEnquiryActivity :exec
DELETE FROM enquiry_activities WHERE id = $1;

-- name: GetEnquiryActivities :many
SELECT ea.*, a.name AS activity_name, a.stations_count, s.name AS site_name
FROM enquiry_activities ea
JOIN activities a ON a.id = ea.activity_id
LEFT JOIN sites s ON s.id = ea.site_id
WHERE ea.enquiry_id = $1
ORDER BY ea.start_time NULLS LAST, ea.id;

-- name: GetEnquiryActivity :one
SELECT * FROM enquiry_activities WHERE id = $1;

-- name: GetActivityNamesForEnquiries :many
SELECT ea.enquiry_id, a.name AS activity_name
FROM enquiry_activities ea
JOIN activities a ON a.id = ea.activity_id
WHERE ea.enquiry_id = ANY($1::uuid[])
ORDER BY ea.enquiry_id, a.name;
