package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/martinrenvoize/belay/internal/calendar"
	"github.com/martinrenvoize/belay/internal/db"
	"github.com/martinrenvoize/belay/internal/notify"
)

func (h *Handler) InstructorMe(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	instr, err := h.q.GetInstructor(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusNotFound, "instructor not found")
		return
	}
	ct, _ := h.q.GetOrCreateCalendarToken(r.Context(), instr.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"id":                   instr.ID,
		"name":                 instr.Name,
		"email":                instr.Email,
		"phone":                instr.Phone,
		"telegram_chat_id":     instr.TelegramChatID,
		"notification_channel": instr.NotificationChannel,
		"active":               instr.Active,
		"ical_url":             fmt.Sprintf("%s/ical/%s", h.cfg.BaseURL, ct.Token),
	})
}

func (h *Handler) UpdateInstructorMe(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	instr, err := h.q.GetInstructor(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusNotFound, "instructor not found")
		return
	}
	var body struct {
		NotificationChannel string  `json:"notification_channel"`
		Phone               *string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.NotificationChannel == "" {
		body.NotificationChannel = instr.NotificationChannel
	}
	channelChanged := body.NotificationChannel != instr.NotificationChannel
	updated, err := h.q.UpdateInstructor(r.Context(), db.UpdateInstructorParams{
		ID:                  instr.ID,
		Name:                instr.Name,
		Email:               instr.Email,
		Phone:               body.Phone,
		TelegramChatID:      instr.TelegramChatID,
		NotificationChannel: body.NotificationChannel,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}

	// Re-send outstanding polls via the new channel.
	if channelChanged {
		go h.rechasePolls(context.Background(), updated)
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) rechasePolls(ctx context.Context, instr db.Instructor) {
	polls, err := h.q.GetActivePollsForInstructor(ctx, instr.ID)
	if err != nil || len(polls) == 0 {
		return
	}
	newChannel, newContactID := instrContact(instr.NotificationChannel, instr.Email, instr.TelegramChatID)
	for _, p := range polls {
		if p.CurrentResponse != nil {
			continue // already responded via old channel
		}
		if _, err := h.q.UpdatePollChannel(ctx, db.UpdatePollChannelParams{
			ID:      p.ID,
			Channel: newChannel,
		}); err != nil {
			slog.Error("update poll channel", "poll_id", p.ID, "err", err)
			continue
		}
		enquiry, err := h.q.GetEnquiry(ctx, p.EnquiryID)
		if err != nil {
			continue
		}
		pollURL := fmt.Sprintf("%s/poll/%s", h.cfg.BaseURL, p.Token)
		msg := notify.Message{
			Subject: fmt.Sprintf("Availability request: %s on %s", enquiry.GroupName, enquiry.RequestedDate.Time.Format("2 Jan 2006")),
			Body: fmt.Sprintf(
				"Hi %s,\n\nWe've updated your notification preferences. Here is the outstanding availability request for %s on %s:\n\nParticipants: %d\n\nPlease respond here:\n%s",
				instr.Name, enquiry.GroupName,
				enquiry.RequestedDate.Time.Format("Monday, 2 January 2006"),
				enquiry.ParticipantCount, pollURL,
			),
		}
		if err := h.notifier.Send(ctx, newChannel, newContactID, instr.Name, msg); err != nil {
			slog.Error("rechaase poll send", "poll_id", p.ID, "err", err)
		}
	}
}

func (h *Handler) TelegramConnect(w http.ResponseWriter, r *http.Request) {
	if h.cfg.TelegramBotName == "" {
		writeError(w, http.StatusServiceUnavailable, "telegram not configured")
		return
	}
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}

	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}
	token := hex.EncodeToString(tokenBytes)

	// Clear existing chat_id so status returns unverified while the instructor is connecting.
	if err := h.q.SetInstructorTelegramChatID(r.Context(), db.SetInstructorTelegramChatIDParams{
		ID:             session.SubjectID.UUID,
		TelegramChatID: nil,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reset telegram connection")
		return
	}

	if err := h.q.CreateTelegramConnectToken(r.Context(), db.CreateTelegramConnectTokenParams{
		Token:        token,
		InstructorID: session.SubjectID.UUID,
		ExpiresAt:    pgtype.Timestamptz{Time: time.Now().Add(15 * time.Minute), Valid: true},
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create connect token")
		return
	}

	link := fmt.Sprintf("https://t.me/%s?start=%s", h.cfg.TelegramBotName, token)
	writeJSON(w, http.StatusOK, map[string]string{"link": link})
}

func (h *Handler) TelegramStatus(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	instr, err := h.q.GetInstructor(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusNotFound, "instructor not found")
		return
	}
	verified := instr.TelegramChatID != nil && *instr.TelegramChatID != ""
	writeJSON(w, http.StatusOK, map[string]any{"verified": verified})
}

func (h *Handler) InstructorQualifications(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	quals, err := h.q.GetQualificationsByInstructor(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch qualifications")
		return
	}
	if quals == nil {
		quals = []db.GetQualificationsByInstructorRow{}
	}
	writeJSON(w, http.StatusOK, quals)
}

func (h *Handler) InstructorActivities(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	instr, err := h.q.GetInstructor(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusNotFound, "instructor not found")
		return
	}
	activities, err := h.q.ListActivities(r.Context(), instr.OrganisationID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch activities")
		return
	}
	if activities == nil {
		activities = []db.Activity{}
	}
	writeJSON(w, http.StatusOK, activities)
}

type bookingSlot struct {
	ActivityName string  `json:"activity_name"`
	StartTime    *string `json:"start_time"`
	EndTime      *string `json:"end_time"`
	Role         string  `json:"role"`
}

type confirmedBookingResponse struct {
	ID               uuid.UUID      `json:"id"`
	GroupName        string         `json:"group_name"`
	RequestedDate    string         `json:"requested_date"`
	ParticipantCount int32          `json:"participant_count"`
	Slots            []bookingSlot  `json:"slots"`
	OtherInstructors []string       `json:"other_instructors"`
}

func (h *Handler) InstructorBookings(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	assignments, err := h.q.GetInstructorAssignmentsWithDetails(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch bookings")
		return
	}

	// Group assignments by booking ID preserving order.
	type bookingEntry struct {
		resp  confirmedBookingResponse
		index int
	}
	seen := map[uuid.UUID]*bookingEntry{}
	order := []uuid.UUID{}

	for _, a := range assignments {
		entry, exists := seen[a.BookingID]
		if !exists {
			dateStr := ""
			if a.RequestedDate.Valid {
				dateStr = a.RequestedDate.Time.Format("2006-01-02")
			}
			entry = &bookingEntry{
				resp: confirmedBookingResponse{
					ID:               a.BookingID,
					GroupName:        a.GroupName,
					RequestedDate:    dateStr,
					ParticipantCount: int32(a.ParticipantCount),
					Slots:            []bookingSlot{},
					OtherInstructors: []string{},
				},
				index: len(order),
			}
			seen[a.BookingID] = entry
			order = append(order, a.BookingID)
		}
		slot := bookingSlot{
			ActivityName: a.ActivityName,
			Role:         a.Role,
		}
		if a.StartTime.Valid {
			t := a.StartTime.Time.Format(time.RFC3339)
			slot.StartTime = &t
		}
		if a.EndTime.Valid {
			t := a.EndTime.Time.Format(time.RFC3339)
			slot.EndTime = &t
		}
		entry.resp.Slots = append(entry.resp.Slots, slot)
	}

	// Fetch other instructors for each booking.
	ctx := r.Context()
	for _, bookingID := range order {
		allAssignments, err := h.q.GetAssignmentsByBooking(ctx, bookingID)
		if err != nil {
			continue
		}
		entry := seen[bookingID]
		for _, ba := range allAssignments {
			if ba.InstructorID != session.SubjectID.UUID {
				entry.resp.OtherInstructors = append(entry.resp.OtherInstructors, ba.InstructorName)
			}
		}
	}

	result := make([]confirmedBookingResponse, len(order))
	for _, bookingID := range order {
		e := seen[bookingID]
		result[e.index] = e.resp
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) InstructorCalendar(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		http.Error(w, "invalid token", http.StatusBadRequest)
		return
	}
	ct, err := h.q.GetCalendarToken(r.Context(), token)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	instr, err := h.q.GetInstructor(r.Context(), ct.InstructorID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	rows, _ := h.q.GetInstructorAssignmentsWithDetails(r.Context(), ct.InstructorID)
	events := make([]calendar.BookingEvent, 0, len(rows))
	for _, a := range rows {
		events = append(events, calendar.BookingEvent{
			UID:              fmt.Sprintf("booking-%s-%s@belay", a.BookingID, a.SlotID),
			ActivityNames:    a.ActivityName,
			SiteName:         a.SiteName,
			GroupName:        a.GroupName,
			ParticipantCount: int(a.ParticipantCount),
			Role:             a.Role,
			StartTime:        a.StartTime.Time,
			EndTime:          a.EndTime.Time,
			Status:           "CONFIRMED",
		})
	}

	tentative, _ := h.q.GetInstructorTentativeSlots(r.Context(), ct.InstructorID)
	for _, t := range tentative {
		events = append(events, calendar.BookingEvent{
			UID:              fmt.Sprintf("tentative-%s-%s@belay", t.EnquiryID, t.SlotID),
			ActivityNames:    t.ActivityName,
			SiteName:         t.SiteName,
			GroupName:        t.GroupName,
			ParticipantCount: int(t.ParticipantCount),
			Role:             "pending",
			StartTime:        t.StartTime.Time,
			EndTime:          t.EndTime.Time,
			Status:           "TENTATIVE",
		})
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="belay.ics"`)
	if err := calendar.Write(w, instr.Name, events); err != nil {
		slog.Error("ical write", "err", err)
	}
}

func (h *Handler) InstructorPolls(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	polls, err := h.q.GetActivePollsForInstructor(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch polls")
		return
	}
	if polls == nil {
		polls = []db.GetActivePollsForInstructorRow{}
	}

	type pollSlot struct {
		ActivityName       string  `json:"activity_name"`
		SiteName           *string `json:"site_name"`
		ParticipantCount   int32   `json:"participant_count"`
		QualificationLevel *string `json:"qualification_level"`
		StartTime          *string `json:"start_time"`
		EndTime            *string `json:"end_time"`
	}
	type pollWithRespondents struct {
		db.GetActivePollsForInstructorRow
		Slots       []pollSlot                           `json:"slots"`
		Respondents []db.GetPollRespondentsForEnquiryRow `json:"respondents"`
	}

	qualRows, _ := h.q.GetQualificationsByInstructor(r.Context(), session.SubjectID.UUID)
	qualByActivity := make(map[uuid.UUID]string, len(qualRows))
	for _, q := range qualRows {
		qualByActivity[q.ActivityID] = q.Level
	}

	items := make([]pollWithRespondents, len(polls))
	for i, p := range polls {
		allRespondents, _ := h.q.GetPollRespondentsForEnquiry(r.Context(), p.EnquiryID)
		respondents := make([]db.GetPollRespondentsForEnquiryRow, 0, len(allRespondents))
		for _, resp := range allRespondents {
			if resp.InstructorID != session.SubjectID.UUID {
				respondents = append(respondents, resp)
			}
		}
		activities, _ := h.q.GetEnquiryActivities(r.Context(), p.EnquiryID)
		slots := make([]pollSlot, 0, len(activities))
		for _, ea := range activities {
			slot := pollSlot{
				ActivityName:     ea.ActivityName,
				SiteName:         ea.SiteName,
				ParticipantCount: ea.ParticipantCount,
			}
			if level, ok := qualByActivity[ea.ActivityID]; ok {
				slot.QualificationLevel = &level
			}
			if ea.StartTime.Valid {
				t := ea.StartTime.Time.Format(time.RFC3339)
				slot.StartTime = &t
			}
			if ea.EndTime.Valid {
				t := ea.EndTime.Time.Format(time.RFC3339)
				slot.EndTime = &t
			}
			slots = append(slots, slot)
		}
		items[i] = pollWithRespondents{
			GetActivePollsForInstructorRow: p,
			Slots:                          slots,
			Respondents:                    respondents,
		}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) UpdateInstructorPollResponse(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	pollID, err := uuid.Parse(chi.URLParam(r, "poll_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid poll_id")
		return
	}
	poll, err := h.q.GetPollByID(r.Context(), pollID)
	if err != nil {
		writeError(w, http.StatusNotFound, "poll not found")
		return
	}
	if poll.InstructorID != session.SubjectID.UUID {
		writeError(w, http.StatusForbidden, "not your poll")
		return
	}

	var body struct {
		Response               string  `json:"response"`
		WillingToDualSupervise *bool   `json:"willing_to_dual_supervise"`
		Notes                  *string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if body.Response != "available" && body.Response != "maybe" && body.Response != "unavailable" {
		writeError(w, http.StatusBadRequest, "response must be available, maybe, or unavailable")
		return
	}

	existing, err := h.q.GetResponseByPoll(r.Context(), pollID)
	if err != nil {
		// No response yet — create one (first response via dashboard).
		created, err := h.q.CreateResponse(r.Context(), db.CreateResponseParams{
			PollID:                pollID,
			Response:              body.Response,
			WillingToDualSupervise: body.WillingToDualSupervise,
			Notes:                 body.Notes,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create response")
			return
		}
		_, _ = h.q.UpdatePollStatus(r.Context(), db.UpdatePollStatusParams{
			ID:     pollID,
			Status: "responded",
		})
		go h.tryTransitionToStaffable(context.Background(), poll.EnquiryID)
		writeJSON(w, http.StatusOK, created)
		return
	}
	// Enforce no-downgrade-from-available rule.
	if existing.Response == "available" && body.Response != "available" {
		writeError(w, http.StatusUnprocessableEntity, "cannot change response once marked available; contact an admin")
		return
	}

	updated, err := h.q.UpdateResponse(r.Context(), db.UpdateResponseParams{
		PollID:                pollID,
		Response:              body.Response,
		WillingToDualSupervise: body.WillingToDualSupervise,
		Notes:                 body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update response")
		return
	}
	go h.tryTransitionToStaffable(context.Background(), poll.EnquiryID)
	writeJSON(w, http.StatusOK, updated)
}
