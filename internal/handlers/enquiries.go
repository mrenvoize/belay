package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/martinrenvoize/belay/internal/db"
	"github.com/martinrenvoize/belay/internal/notify"
)

// --- Public ---

func (h *Handler) CreateEnquiry(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	var body struct {
		ContactName      string  `json:"contact_name"`
		ContactEmail     string  `json:"contact_email"`
		ContactPhone     *string `json:"contact_phone"`
		GroupName        string  `json:"group_name"`
		ParticipantCount int32   `json:"participant_count"`
		RequestedDate    string  `json:"requested_date"`
		PreferredTime    *string `json:"preferred_time"`
		DateFlexible     bool    `json:"date_flexible"`
		ActivityID       *string `json:"activity_id"`
		Notes            *string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
		body.ContactName == "" || body.ContactEmail == "" || body.GroupName == "" || body.RequestedDate == "" {
		writeError(w, http.StatusBadRequest, "contact_name, contact_email, group_name and requested_date are required")
		return
	}
	t, err := time.Parse("2006-01-02", body.RequestedDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid requested_date format (expected YYYY-MM-DD)")
		return
	}
	var activityID uuid.NullUUID
	if body.ActivityID != nil && *body.ActivityID != "" {
		parsed, err := uuid.Parse(*body.ActivityID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid activity_id")
			return
		}
		activityID = uuid.NullUUID{UUID: parsed, Valid: true}
	}
	enquiry, err := h.q.CreateEnquiry(r.Context(), db.CreateEnquiryParams{
		OrganisationID:   orgID,
		ContactName:      body.ContactName,
		ContactEmail:     body.ContactEmail,
		ContactPhone:     body.ContactPhone,
		GroupName:        body.GroupName,
		ParticipantCount: body.ParticipantCount,
		RequestedDate:    pgtype.Date{Time: t, Valid: true},
		PreferredTime:    body.PreferredTime,
		DateFlexible:     body.DateFlexible,
		ActivityID:       activityID,
		Notes:            body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create enquiry")
		return
	}

	// Send confirmation email to the requester.
	activityName := "your chosen activity"
	if activityID.Valid {
		if activity, err := h.q.GetActivity(r.Context(), activityID.UUID); err == nil {
			activityName = activity.Name
		}
	}
	dateStr := enquiry.RequestedDate.Time.Format("Monday, 2 January 2006")
	timeStr := ""
	if enquiry.PreferredTime != nil && *enquiry.PreferredTime != "" {
		timeStr = " at " + *enquiry.PreferredTime
	}
	confirmMsg := notify.Message{
		Subject: "We've received your enquiry — Belay",
		Body: fmt.Sprintf(
			"Hi %s,\n\nThank you for your enquiry! We've received your request to book %s for %s on %s%s.\n\nWe'll now check instructor availability and get back to you as soon as we can.\n\nIf you have any questions in the meantime, just reply to this email.",
			body.ContactName,
			activityName,
			body.GroupName,
			dateStr,
			timeStr,
		),
	}
	if err := h.email.Send(r.Context(), body.ContactEmail, body.ContactName, confirmMsg); err != nil {
		slog.ErrorContext(r.Context(), "failed to send enquiry confirmation email", "err", err, "email", body.ContactEmail)
	}

	writeJSON(w, http.StatusCreated, enquiry)
}

func (h *Handler) ListPublicActivities(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	activities, err := h.q.ListActivitiesPublic(r.Context(), orgID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list activities")
		return
	}
	if activities == nil {
		activities = []db.ListActivitiesPublicRow{}
	}
	writeJSON(w, http.StatusOK, activities)
}

// --- Admin ---

func (h *Handler) ListEnquiries(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	enquiries, err := h.q.ListEnquiries(r.Context(), db.ListEnquiriesParams{
		OrganisationID: orgID,
		Column2:        r.URL.Query().Get("status"),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list enquiries")
		return
	}
	if enquiries == nil {
		enquiries = []db.Enquiry{}
	}
	writeJSON(w, http.StatusOK, enquiries)
}

type enquiryPollDetail struct {
	db.GetPollsByEnquiryRow
	Response *db.AvailabilityResponse `json:"response"`
}

type enquiryDetailResponse struct {
	db.Enquiry
	ActivityName *string                     `json:"activity_name"`
	Activities   []db.GetEnquiryActivitiesRow `json:"activities"`
	Polls        []enquiryPollDetail          `json:"polls"`
}

func (h *Handler) GetEnquiryDetail(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	enquiry, err := h.q.GetEnquiry(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "enquiry not found")
		return
	}
	var activityName *string
	if enquiry.ActivityID.Valid {
		if act, err := h.q.GetActivity(r.Context(), enquiry.ActivityID.UUID); err == nil {
			activityName = &act.Name
		}
	}
	activities, _ := h.q.GetEnquiryActivities(r.Context(), id)
	if activities == nil {
		activities = []db.GetEnquiryActivitiesRow{}
	}
	rawPolls, _ := h.q.GetPollsByEnquiry(r.Context(), id)
	polls := make([]enquiryPollDetail, len(rawPolls))
	for i, p := range rawPolls {
		detail := enquiryPollDetail{GetPollsByEnquiryRow: p}
		if resp, err := h.q.GetResponseByPoll(r.Context(), p.ID); err == nil {
			detail.Response = &resp
		}
		polls[i] = detail
	}
	writeJSON(w, http.StatusOK, enquiryDetailResponse{
		Enquiry:      enquiry,
		ActivityName: activityName,
		Activities:   activities,
		Polls:        polls,
	})
}

func (h *Handler) CanvassEnquiry(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	enquiry, err := h.q.GetEnquiry(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "enquiry not found")
		return
	}
	if enquiry.Status != "new" {
		writeError(w, http.StatusConflict, "enquiry is not in 'new' status")
		return
	}

	// Resolve the activity name and build the qualified instructor list.
	activityName := ""
	var instructors []db.Instructor
	if enquiry.ActivityID.Valid {
		if act, err := h.q.GetActivity(r.Context(), enquiry.ActivityID.UUID); err == nil {
			activityName = act.Name
		}
		instructors, err = h.q.GetQualifiedInstructorsForActivities(r.Context(), db.GetQualifiedInstructorsForActivitiesParams{
			Column1:        []uuid.UUID{enquiry.ActivityID.UUID},
			OrganisationID: enquiry.OrganisationID,
		})
	} else {
		// No activity specified — poll all active instructors.
		instructors, err = h.q.ListInstructors(r.Context(), db.ListInstructorsParams{
			OrganisationID: enquiry.OrganisationID,
			Column2:        true,
		})
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list instructors")
		return
	}

	// Build human-readable date/time string for the poll email.
	dateStr := enquiry.RequestedDate.Time.Format("Monday, 2 January 2006")
	scheduleStr := dateStr
	if enquiry.PreferredTime != nil && *enquiry.PreferredTime != "" {
		scheduleStr += " at " + *enquiry.PreferredTime
	}
	if enquiry.DateFlexible {
		scheduleStr += " (date/time flexible)"
	}

	activityLine := ""
	if activityName != "" {
		activityLine = fmt.Sprintf("Activity: %s\n", activityName)
	}

	expiresAt := pgtype.Timestamptz{Time: time.Now().Add(48 * time.Hour), Valid: true}
	for _, instr := range instructors {
		poll, err := h.q.CreatePoll(r.Context(), db.CreatePollParams{
			EnquiryID:    id,
			InstructorID: instr.ID,
			Channel:      instr.NotificationChannel,
			ExpiresAt:    expiresAt,
		})
		if err != nil {
			slog.Error("failed to create poll", "instructor_id", instr.ID, "err", err)
			continue
		}
		pollURL := fmt.Sprintf("%s/poll/%s", h.cfg.BaseURL, poll.Token)
		msg := notify.Message{
			Subject: fmt.Sprintf("Availability request: %s on %s", enquiry.GroupName, enquiry.RequestedDate.Time.Format("2 Jan 2006")),
			Body: fmt.Sprintf(
				"Hi %s,\n\nWe'd love to know if you're available for the following session:\n\nGroup: %s\n%sDate: %s\nParticipants: %d\n\nPlease respond here:\n%s\n\nThis link expires in 48 hours.",
				instr.Name,
				enquiry.GroupName,
				activityLine,
				scheduleStr,
				enquiry.ParticipantCount,
				pollURL,
			),
		}
		if err := h.email.Send(r.Context(), instr.Email, instr.Name, msg); err != nil {
			slog.Error("failed to send poll notification", "instructor_id", instr.ID, "err", err)
		}
	}
	updated, err := h.q.UpdateEnquiryStatus(r.Context(), db.UpdateEnquiryStatusParams{
		ID:     id,
		Status: "canvassing",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update enquiry status")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) ConfirmEnquiry(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	_, err = h.q.GetEnquiry(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "enquiry not found")
		return
	}
	session := SessionFromContext(r.Context())
	_, _ = h.q.CreateBooking(r.Context(), db.CreateBookingParams{
		EnquiryID:   id,
		ConfirmedBy: session.Email,
	})
	updated, err := h.q.UpdateEnquiryStatus(r.Context(), db.UpdateEnquiryStatusParams{
		ID:     id,
		Status: "confirmed",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update enquiry status")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) DeclineEnquiry(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	updated, err := h.q.UpdateEnquiryStatus(r.Context(), db.UpdateEnquiryStatusParams{
		ID:     id,
		Status: "declined",
	})
	if err != nil {
		writeError(w, http.StatusNotFound, "enquiry not found")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
