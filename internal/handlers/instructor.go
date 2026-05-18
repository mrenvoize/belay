package handlers

import (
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
	writeJSON(w, http.StatusOK, updated)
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

func (h *Handler) InstructorBookings(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())
	if !session.SubjectID.Valid {
		writeError(w, http.StatusInternalServerError, "session missing subject")
		return
	}
	bookings, err := h.q.GetInstructorConfirmedBookings(r.Context(), session.SubjectID.UUID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch bookings")
		return
	}
	if bookings == nil {
		bookings = []db.GetInstructorConfirmedBookingsRow{}
	}
	writeJSON(w, http.StatusOK, bookings)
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
			BookingID:         a.BookingID,
			EnquiryActivityID: a.SlotID,
			ActivityNames:     a.ActivityName,
			SiteName:          a.SiteName,
			GroupName:         a.GroupName,
			ParticipantCount:  int(a.ParticipantCount),
			Role:              a.Role,
			StartTime:         a.StartTime.Time,
			EndTime:           a.EndTime.Time,
			Status:            "CONFIRMED",
		})
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="belay.ics"`)
	if err := calendar.Write(w, instr.Name, events); err != nil {
		slog.Error("ical write", "err", err)
	}
}
