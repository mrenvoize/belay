-- name: CreateBooking :one
INSERT INTO bookings (enquiry_id, confirmed_by, internal_notes)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetBooking :one
SELECT * FROM bookings WHERE id = $1;

-- name: GetBookingByEnquiry :one
SELECT * FROM bookings WHERE enquiry_id = $1;

-- name: AddAssignment :one
INSERT INTO booking_assignments (booking_id, enquiry_activity_id, instructor_id, role)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateAssignment :one
UPDATE booking_assignments SET role = $2 WHERE id = $1 RETURNING *;

-- name: RemoveAssignment :exec
DELETE FROM booking_assignments WHERE id = $1;

-- name: GetAssignmentsByBooking :many
SELECT ba.*, i.name AS instructor_name, i.email AS instructor_email
FROM booking_assignments ba
JOIN instructors i ON i.id = ba.instructor_id
WHERE ba.booking_id = $1
ORDER BY ba.enquiry_activity_id, i.name;

-- name: GetAssignmentsByEnquiryActivity :many
SELECT ba.*, i.name AS instructor_name
FROM booking_assignments ba
JOIN instructors i ON i.id = ba.instructor_id
WHERE ba.enquiry_activity_id = $1;

-- name: CreateDualSupervision :one
INSERT INTO dual_supervision_assignments (booking_id, instructor_id, enquiry_activity_id_1, enquiry_activity_id_2)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: RemoveDualSupervision :exec
DELETE FROM dual_supervision_assignments WHERE id = $1;

-- name: GetDualSupervisionsByBooking :many
SELECT * FROM dual_supervision_assignments WHERE booking_id = $1;

-- name: GetInstructorConfirmedBookings :many
SELECT b.*, e.requested_date, e.group_name, e.participant_count
FROM bookings b
JOIN enquiries e ON e.id = b.enquiry_id
JOIN booking_assignments ba ON ba.booking_id = b.id
WHERE ba.instructor_id = $1
ORDER BY e.requested_date;

-- name: GetDualSupervisionForBookingInstructorSlot :one
SELECT * FROM dual_supervision_assignments
WHERE booking_id = $1
  AND instructor_id = $2
  AND (enquiry_activity_id_1 = $3 OR enquiry_activity_id_2 = $3);

-- name: GetInstructorTentativeSlots :many
-- Returns activity slots for enquiries where the instructor responded available/maybe
-- but the enquiry is not yet confirmed/declined/cancelled.
SELECT
  e.id AS enquiry_id,
  ea.id AS slot_id,
  ea.start_time,
  ea.end_time,
  ea.participant_count,
  a.name AS activity_name,
  COALESCE(s.name, '') AS site_name,
  e.group_name
FROM availability_responses ar
JOIN availability_polls ap ON ap.id = ar.poll_id
JOIN enquiries e ON e.id = ap.enquiry_id
JOIN enquiry_activities ea ON ea.enquiry_id = e.id
JOIN activities a ON a.id = ea.activity_id
LEFT JOIN sites s ON s.id = ea.site_id
WHERE ap.instructor_id = $1
  AND ar.response IN ('available', 'maybe')
  AND e.status NOT IN ('confirmed', 'declined', 'cancelled')
  AND ea.start_time IS NOT NULL
ORDER BY ea.start_time;

-- name: GetInstructorAssignmentsForBooking :many
SELECT ba.enquiry_activity_id AS slot_id, ba.role,
       ea.start_time, ea.end_time
FROM booking_assignments ba
JOIN enquiry_activities ea ON ea.id = ba.enquiry_activity_id
WHERE ba.booking_id = $1
  AND ba.instructor_id = $2
  AND ea.start_time IS NOT NULL;

-- name: GetPublicConfirmedBookings :many
SELECT
  ea.id AS slot_id,
  ea.start_time,
  ea.end_time,
  a.name AS activity_name,
  COALESCE(s.name, '') AS site_name
FROM enquiry_activities ea
JOIN activities a ON a.id = ea.activity_id
LEFT JOIN sites s ON s.id = ea.site_id
JOIN enquiries e ON e.id = ea.enquiry_id
JOIN bookings b ON b.enquiry_id = e.id
WHERE ea.start_time IS NOT NULL
  AND e.status = 'confirmed'
  AND e.organisation_id = $1
ORDER BY ea.start_time;

-- name: GetInstructorAssignmentsWithDetails :many
SELECT
  ba.id,
  ba.booking_id,
  ba.role,
  ea.id AS slot_id,
  ea.start_time,
  ea.end_time,
  ea.participant_count,
  a.name AS activity_name,
  COALESCE(s.name, '') AS site_name,
  e.group_name,
  e.requested_date
FROM booking_assignments ba
JOIN enquiry_activities ea ON ea.id = ba.enquiry_activity_id
JOIN activities a ON a.id = ea.activity_id
LEFT JOIN sites s ON s.id = ea.site_id
JOIN bookings b ON b.id = ba.booking_id
JOIN enquiries e ON e.id = b.enquiry_id
WHERE ba.instructor_id = $1
  AND ea.start_time IS NOT NULL
ORDER BY ea.start_time;
