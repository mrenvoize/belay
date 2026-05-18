package handlers

import (
	"encoding/json"
	"net/http"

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
	writeJSON(w, http.StatusOK, instr)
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
		TelegramChatID      *string `json:"telegram_chat_id"`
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
		TelegramChatID:      body.TelegramChatID,
		NotificationChannel: body.NotificationChannel,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}
	writeJSON(w, http.StatusOK, updated)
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
