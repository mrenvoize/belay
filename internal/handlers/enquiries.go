package handlers

import (
	"context"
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

// runCanvass polls qualified instructors for an enquiry. It derives the activity
// list from enquiry_activities rows so it works for multi-activity bookings.
func (h *Handler) runCanvass(ctx context.Context, enquiry db.Enquiry) error {
	slots, err := h.q.GetEnquiryActivities(ctx, enquiry.ID)
	if err != nil {
		return fmt.Errorf("get enquiry activities: %w", err)
	}

	activityIDs := make([]uuid.UUID, 0, len(slots))
	activityNames := make([]string, 0, len(slots))
	for _, s := range slots {
		activityIDs = append(activityIDs, s.ActivityID)
		activityNames = append(activityNames, s.ActivityName)
	}

	var instructors []db.Instructor
	if len(activityIDs) > 0 && enquiry.SiteID.Valid {
		instructors, err = h.q.GetQualifiedInstructorsForActivityAtSite(ctx, db.GetQualifiedInstructorsForActivityAtSiteParams{
			Column1:        activityIDs,
			OrganisationID: enquiry.OrganisationID,
			SiteID:         enquiry.SiteID.UUID,
		})
	} else if len(activityIDs) > 0 {
		instructors, err = h.q.GetQualifiedInstructorsForActivities(ctx, db.GetQualifiedInstructorsForActivitiesParams{
			Column1:        activityIDs,
			OrganisationID: enquiry.OrganisationID,
		})
	} else {
		instructors, err = h.q.ListInstructors(ctx, db.ListInstructorsParams{
			OrganisationID: enquiry.OrganisationID,
			Column2:        true,
		})
	}
	if err != nil {
		return fmt.Errorf("list instructors: %w", err)
	}

	dateStr := enquiry.RequestedDate.Time.Format("Monday, 2 January 2006")
	scheduleStr := dateStr
	if enquiry.PreferredTime != nil && *enquiry.PreferredTime != "" {
		scheduleStr += " at " + *enquiry.PreferredTime
	}
	if enquiry.DateFlexible {
		scheduleStr += " (date/time flexible)"
	}
	activityLine := ""
	if len(activityNames) > 0 {
		activityLine = fmt.Sprintf("Activities: %s\n", joinStrings(activityNames))
	}

	expiresAt := pgtype.Timestamptz{Time: time.Now().Add(48 * time.Hour), Valid: true}
	for _, instr := range instructors {
		poll, err := h.q.CreatePoll(ctx, db.CreatePollParams{
			EnquiryID:    enquiry.ID,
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
				instr.Name, enquiry.GroupName, activityLine, scheduleStr,
				enquiry.ParticipantCount, pollURL,
			),
		}
		contact, contactID := instrContact(instr.NotificationChannel, instr.Email, instr.TelegramChatID)
		if err := h.notifier.Send(ctx, contact, contactID, instr.Name, msg); err != nil {
			slog.Error("failed to send poll notification", "instructor_id", instr.ID, "err", err)
		}
	}

	if _, err := h.q.UpdateEnquiryStatus(ctx, db.UpdateEnquiryStatusParams{
		ID: enquiry.ID, Status: "canvassing",
	}); err != nil {
		return fmt.Errorf("update enquiry status: %w", err)
	}
	return nil
}

func joinStrings(ss []string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}

// --- Public ---

func (h *Handler) CreateEnquiry(w http.ResponseWriter, r *http.Request) {
	org, ok := h.resolveOrg(w, r)
	if !ok {
		return
	}
	var body struct {
		ContactName      string   `json:"contact_name"`
		ContactEmail     string   `json:"contact_email"`
		ContactPhone     *string  `json:"contact_phone"`
		GroupName        string   `json:"group_name"`
		ParticipantCount int32    `json:"participant_count"`
		RequestedDate    string   `json:"requested_date"`
		PreferredTime    string   `json:"preferred_time"`
		DateFlexible     bool     `json:"date_flexible"`
		ActivityIDs      []string `json:"activity_ids"`
		Notes            *string  `json:"notes"`
		Section          *string  `json:"section"`
		SiteID           *string  `json:"site_id"`
		OrganisationType *string  `json:"organisation_type"`
		EndDate          *string  `json:"end_date"`
		EndTime          *string  `json:"end_time"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
		body.ContactName == "" || body.ContactEmail == "" || body.GroupName == "" ||
		body.RequestedDate == "" || body.PreferredTime == "" {
		writeError(w, http.StatusBadRequest, "contact_name, contact_email, group_name, requested_date and preferred_time are required")
		return
	}
	t, err := time.Parse("2006-01-02", body.RequestedDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid requested_date format (expected YYYY-MM-DD)")
		return
	}
	var slotStart pgtype.Timestamptz
	if pt, err := time.Parse("15:04", body.PreferredTime); err == nil {
		combined := time.Date(t.Year(), t.Month(), t.Day(), pt.Hour(), pt.Minute(), 0, 0, time.UTC)
		slotStart = pgtype.Timestamptz{Time: combined, Valid: true}
	}
	var enquirySiteID uuid.NullUUID
	if body.SiteID != nil && *body.SiteID != "" {
		if sid, err := uuid.Parse(*body.SiteID); err == nil {
			enquirySiteID = uuid.NullUUID{UUID: sid, Valid: true}
		}
	}
	var endDate pgtype.Date
	if body.EndDate != nil && *body.EndDate != "" {
		if ed, err := time.Parse("2006-01-02", *body.EndDate); err == nil {
			endDate = pgtype.Date{Time: ed, Valid: true}
		}
	}
	enquiry, err := h.q.CreateEnquiry(r.Context(), db.CreateEnquiryParams{
		OrganisationID:   org.ID,
		ContactName:      body.ContactName,
		ContactEmail:     body.ContactEmail,
		ContactPhone:     body.ContactPhone,
		GroupName:        body.GroupName,
		ParticipantCount: body.ParticipantCount,
		RequestedDate:    pgtype.Date{Time: t, Valid: true},
		PreferredTime:    &body.PreferredTime,
		DateFlexible:     body.DateFlexible,
		Notes:            body.Notes,
		Section:          body.Section,
		SiteID:           enquirySiteID,
		OrganisationType: body.OrganisationType,
		EndDate:          endDate,
		EndTime:          body.EndTime,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create enquiry")
		return
	}

	// Create one enquiry_activity row per selected activity.
	var activityNames []string
	for _, idStr := range body.ActivityIDs {
		activityID, err := uuid.Parse(idStr)
		if err != nil {
			continue
		}
		if _, err := h.q.AddEnquiryActivity(r.Context(), db.AddEnquiryActivityParams{
			EnquiryID:        enquiry.ID,
			ActivityID:       activityID,
			SiteID:           enquirySiteID,
			ParticipantCount: body.ParticipantCount,
			StartTime:        slotStart,
		}); err != nil {
			slog.ErrorContext(r.Context(), "failed to add enquiry activity", "activity_id", activityID, "err", err)
			continue
		}
		if act, err := h.q.GetActivity(r.Context(), activityID); err == nil {
			activityNames = append(activityNames, act.Name)
		}
	}

	// Confirmation email to the requester.
	activityDesc := "your chosen activity"
	if len(activityNames) > 0 {
		activityDesc = joinStrings(activityNames)
	}
	timeStr := ""
	if body.PreferredTime != "" {
		timeStr = " at " + body.PreferredTime
	}
	confirmMsg := notify.Message{
		Subject: "We've received your enquiry — Belay",
		Body: fmt.Sprintf(
			"Hi %s,\n\nThank you for your enquiry! We've received your request to book %s for %s on %s%s.\n\nWe'll now check instructor availability and get back to you as soon as we can.\n\nIf you have any questions in the meantime, just reply to this email.",
			body.ContactName, activityDesc, body.GroupName,
			enquiry.RequestedDate.Time.Format("Monday, 2 January 2006"), timeStr,
		),
	}
	if err := h.notifier.Send(r.Context(), "email", body.ContactEmail, body.ContactName, confirmMsg); err != nil {
		slog.ErrorContext(r.Context(), "failed to send enquiry confirmation email", "err", err)
	}

	// Auto-canvass if enabled and at least one activity was specified.
	if org.AutoCanvassing && len(body.ActivityIDs) > 0 {
		if err := h.runCanvass(r.Context(), enquiry); err != nil {
			slog.ErrorContext(r.Context(), "auto-canvass failed", "enquiry_id", enquiry.ID, "err", err)
		}
	}

	writeJSON(w, http.StatusCreated, enquiry)
}

func (h *Handler) ListPublicActivities(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	if siteIDStr := r.URL.Query().Get("site_id"); siteIDStr != "" {
		siteID, err := uuid.Parse(siteIDStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid site_id")
			return
		}
		rows, err := h.q.ListActivitiesBySite(r.Context(), siteID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to list activities")
			return
		}
		if rows == nil {
			rows = []db.ListActivitiesBySiteRow{}
		}
		writeJSON(w, http.StatusOK, rows)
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

func (h *Handler) ListPublicSites(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	sites, err := h.q.ListSitesPublic(r.Context(), orgID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list sites")
		return
	}
	if sites == nil {
		sites = []db.ListSitesPublicRow{}
	}
	writeJSON(w, http.StatusOK, sites)
}

// --- Admin ---

type enquiryListItem struct {
	db.Enquiry
	ActivityNames []string `json:"activity_names"`
}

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

	ids := make([]uuid.UUID, len(enquiries))
	for i, e := range enquiries {
		ids[i] = e.ID
	}
	actRows, _ := h.q.GetActivityNamesForEnquiries(r.Context(), ids)
	actMap := make(map[uuid.UUID][]string)
	for _, row := range actRows {
		actMap[row.EnquiryID] = append(actMap[row.EnquiryID], row.ActivityName)
	}

	items := make([]enquiryListItem, len(enquiries))
	for i, e := range enquiries {
		names := actMap[e.ID]
		if names == nil {
			names = []string{}
		}
		items[i] = enquiryListItem{Enquiry: e, ActivityNames: names}
	}
	writeJSON(w, http.StatusOK, items)
}

type enquiryPollDetail struct {
	db.GetPollsByEnquiryRow
	Response *db.AvailabilityResponse `json:"response"`
}

type enquiryDetailResponse struct {
	db.Enquiry
	Activities       []db.GetEnquiryActivitiesRow       `json:"activities"`
	Polls            []enquiryPollDetail                 `json:"polls"`
	Booking          *db.Booking                        `json:"booking,omitempty"`
	Assignments      []db.GetAssignmentsByBookingRow     `json:"assignments,omitempty"`
	DualSupervisions []db.DualSupervisionAssignment      `json:"dual_supervisions,omitempty"`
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
	resp := enquiryDetailResponse{
		Enquiry:    enquiry,
		Activities: activities,
		Polls:      polls,
	}
	if booking, err := h.q.GetBookingByEnquiry(r.Context(), id); err == nil {
		resp.Booking = &booking
		if assignments, err := h.q.GetAssignmentsByBooking(r.Context(), booking.ID); err == nil {
			resp.Assignments = assignments
		}
		if ds, err := h.q.GetDualSupervisionsByBooking(r.Context(), booking.ID); err == nil {
			resp.DualSupervisions = ds
		}
	}
	writeJSON(w, http.StatusOK, resp)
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
	if err := h.runCanvass(r.Context(), enquiry); err != nil {
		writeError(w, http.StatusInternalServerError, "canvassing failed")
		return
	}
	updated, err := h.q.GetEnquiry(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reload enquiry")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) ChasePoll(w http.ResponseWriter, r *http.Request) {
	enquiryID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid enquiry id")
		return
	}
	pollID, err := uuid.Parse(chi.URLParam(r, "poll_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid poll id")
		return
	}
	poll, err := h.q.GetPollByID(r.Context(), pollID)
	if err != nil || poll.EnquiryID != enquiryID {
		writeError(w, http.StatusNotFound, "poll not found")
		return
	}
	if poll.Status == "responded" {
		writeError(w, http.StatusConflict, "instructor has already responded")
		return
	}
	enquiry, err := h.q.GetEnquiry(r.Context(), enquiryID)
	if err != nil {
		writeError(w, http.StatusNotFound, "enquiry not found")
		return
	}
	pollURL := fmt.Sprintf("%s/poll/%s", h.cfg.BaseURL, poll.Token)
	msg := notify.Message{
		Subject: fmt.Sprintf("Reminder: availability request for %s on %s", enquiry.GroupName, enquiry.RequestedDate.Time.Format("2 Jan 2006")),
		Body: fmt.Sprintf(
			"Hi %s,\n\nWe're still hoping you can help with the following session and haven't heard back from you yet.\n\nGroup: %s\nDate: %s\nParticipants: %d\n\nPlease respond here:\n%s\n\nThank you!",
			poll.InstructorName, enquiry.GroupName,
			enquiry.RequestedDate.Time.Format("Monday, 2 January 2006"),
			enquiry.ParticipantCount, pollURL,
		),
	}
	contact, contactID := instrContact(poll.Channel, poll.InstructorEmail, poll.InstructorTelegramChatID)
	if err := h.notifier.Send(r.Context(), contact, contactID, poll.InstructorName, msg); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to send chase message")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "chase email sent"})
}

func (h *Handler) ConfirmEnquiry(w http.ResponseWriter, r *http.Request) {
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
	session := SessionFromContext(r.Context())
	booking, err := h.q.CreateBooking(r.Context(), db.CreateBookingParams{
		EnquiryID:   id,
		ConfirmedBy: session.Email,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create booking")
		return
	}
	h.autoAssign(r.Context(), booking.ID, id)
	updated, err := h.q.UpdateEnquiryStatus(r.Context(), db.UpdateEnquiryStatusParams{
		ID:     id,
		Status: "confirmed",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update enquiry status")
		return
	}

	// Notify the enquiree that their booking is confirmed.
	dateStr := enquiry.RequestedDate.Time.Format("Monday, 2 January 2006")
	if enquiry.PreferredTime != nil && *enquiry.PreferredTime != "" {
		dateStr += " at " + *enquiry.PreferredTime
	}
	cancelContact := ""
	if len(h.cfg.AdminEmails) > 0 {
		cancelContact = fmt.Sprintf("\n\nNeed to cancel? Email us at %s quoting your group name: %s", h.cfg.AdminEmails[0], enquiry.GroupName)
	}
	confirmMsg := notify.Message{
		Subject: "Your booking is confirmed — Belay",
		Body: fmt.Sprintf(
			"Hi %s,\n\nGreat news! Your booking for %s on %s has been confirmed.\n\nWe look forward to seeing you. If you have any questions, please reply to this email.%s",
			enquiry.ContactName, enquiry.GroupName, dateStr, cancelContact,
		),
	}
	if err := h.notifier.Send(r.Context(), "email", enquiry.ContactEmail, enquiry.ContactName, confirmMsg); err != nil {
		slog.ErrorContext(r.Context(), "failed to send booking confirmation email", "err", err)
	}

	// Notify each assigned instructor.
	if assignments, err := h.q.GetAssignmentsByBooking(r.Context(), booking.ID); err == nil {
		seen := map[uuid.UUID]bool{}
		for _, a := range assignments {
			if seen[a.InstructorID] {
				continue
			}
			seen[a.InstructorID] = true
			instr, err := h.q.GetInstructor(r.Context(), a.InstructorID)
			if err != nil {
				continue
			}
			instrMsg := notify.Message{
				Subject: fmt.Sprintf("Booking confirmed: %s on %s", enquiry.GroupName, enquiry.RequestedDate.Time.Format("2 Jan 2006")),
				Body: fmt.Sprintf(
					"Hi %s,\n\nYou've been assigned to a confirmed booking:\n\nGroup: %s\nDate: %s\nParticipants: %d\n\nThank you for volunteering!",
					instr.Name, enquiry.GroupName, dateStr, enquiry.ParticipantCount,
				),
			}
			contact, contactID := instrContact(instr.NotificationChannel, instr.Email, instr.TelegramChatID)
			if err := h.notifier.Send(r.Context(), contact, contactID, instr.Name, instrMsg); err != nil {
				slog.ErrorContext(r.Context(), "failed to send instructor confirmation", "instructor_id", instr.ID, "err", err)
			}
		}
	}

	writeJSON(w, http.StatusOK, updated)
}

// autoAssign assigns one qualified "available" instructor as lead per activity slot.
func (h *Handler) autoAssign(ctx context.Context, bookingID, enquiryID uuid.UUID) {
	slots, err := h.q.GetEnquiryActivities(ctx, enquiryID)
	if err != nil {
		return
	}
	responses, err := h.q.GetResponsesForEnquiry(ctx, enquiryID)
	if err != nil {
		return
	}
	var availableIDs []uuid.UUID
	for _, r := range responses {
		if r.Response == "available" {
			availableIDs = append(availableIDs, r.InstructorID)
		}
	}
	for _, slot := range slots {
		for _, instrID := range availableIDs {
			qual, err := h.q.GetInstructorQualificationForActivity(ctx, db.GetInstructorQualificationForActivityParams{
				InstructorID: instrID,
				ActivityID:   slot.ActivityID,
			})
			if err != nil || (qual.Level != "basic" && qual.Level != "supervising") {
				continue
			}
			if _, err := h.q.AddAssignment(ctx, db.AddAssignmentParams{
				BookingID:         bookingID,
				EnquiryActivityID: slot.ID,
				InstructorID:      instrID,
				Role:              "lead",
			}); err != nil {
				slog.ErrorContext(ctx, "failed to add assignment", "err", err)
			}
			break // one lead per slot
		}
	}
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

func (h *Handler) CancelEnquiry(w http.ResponseWriter, r *http.Request) {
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
	if enquiry.Status == "cancelled" {
		writeError(w, http.StatusConflict, "enquiry is already cancelled")
		return
	}
	updated, err := h.q.UpdateEnquiryStatus(r.Context(), db.UpdateEnquiryStatusParams{
		ID:     id,
		Status: "cancelled",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to cancel enquiry")
		return
	}
	// Notify the enquiree of the cancellation.
	cancelMsg := notify.Message{
		Subject: "Your booking has been cancelled — Belay",
		Body: fmt.Sprintf(
			"Hi %s,\n\nWe're sorry to let you know that your booking for %s on %s has been cancelled.\n\nIf you believe this is an error or would like to discuss alternative dates, please reply to this email.",
			enquiry.ContactName, enquiry.GroupName,
			enquiry.RequestedDate.Time.Format("Monday, 2 January 2006"),
		),
	}
	if err := h.notifier.Send(r.Context(), "email", enquiry.ContactEmail, enquiry.ContactName, cancelMsg); err != nil {
		slog.ErrorContext(r.Context(), "failed to send cancellation email", "err", err)
	}
	writeJSON(w, http.StatusOK, updated)
}
