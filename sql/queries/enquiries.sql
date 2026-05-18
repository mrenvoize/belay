-- name: CreateEnquiry :one
INSERT INTO enquiries (
    organisation_id, contact_name, contact_email, contact_phone,
    group_name, participant_count, requested_date, preferred_time,
    date_flexible, activity_id, notes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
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

-- name: GetEnquiryActivities :many
SELECT ea.*, a.name AS activity_name, s.name AS site_name
FROM enquiry_activities ea
JOIN activities a ON a.id = ea.activity_id
JOIN sites s ON s.id = ea.site_id
WHERE ea.enquiry_id = $1
ORDER BY ea.start_time;

-- name: GetEnquiryActivity :one
SELECT * FROM enquiry_activities WHERE id = $1;
