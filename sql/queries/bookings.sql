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
