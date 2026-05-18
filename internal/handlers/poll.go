package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/martinrenvoize/belay/internal/db"
)

type activityWithQualification struct {
	db.GetEnquiryActivitiesRow
	QualificationLevel *string `json:"qualification_level"`
}

type pollDetailResponse struct {
	db.GetPollByTokenRow
	Enquiry          *db.Enquiry                  `json:"enquiry"`
	Activities       []activityWithQualification  `json:"activities"`
	AskDualSupervise bool                         `json:"ask_dual_supervise"`
}

func (h *Handler) GetPoll(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid token")
		return
	}
	poll, err := h.q.GetPollByToken(r.Context(), token)
	if err != nil {
		writeError(w, http.StatusNotFound, "poll not found or expired")
		return
	}
	if poll.Status == "expired" || (poll.ExpiresAt.Valid && poll.ExpiresAt.Time.Before(time.Now())) {
		writeError(w, http.StatusGone, "this link has expired")
		return
	}
	enquiry, _ := h.q.GetEnquiry(r.Context(), poll.EnquiryID)
	rows, _ := h.q.GetEnquiryActivities(r.Context(), poll.EnquiryID)
	activities := make([]activityWithQualification, 0, len(rows))
	for _, row := range rows {
		awq := activityWithQualification{GetEnquiryActivitiesRow: row}
		if qual, err := h.q.GetInstructorQualificationForActivity(r.Context(), db.GetInstructorQualificationForActivityParams{
			InstructorID: poll.InstructorID,
			ActivityID:   row.ActivityID,
		}); err == nil {
			awq.QualificationLevel = &qual.Level
		}
		activities = append(activities, awq)
	}
	writeJSON(w, http.StatusOK, pollDetailResponse{
		GetPollByTokenRow: poll,
		Enquiry:           &enquiry,
		Activities:        activities,
		AskDualSupervise:  false,
	})
}

// tryTransitionToStaffable checks whether all activity slots have at least one
// "available" response from a qualified (basic or supervising) instructor, and if
// so moves the enquiry from "canvassing" to "staffable".
func (h *Handler) tryTransitionToStaffable(ctx context.Context, enquiryID uuid.UUID) {
	enquiry, err := h.q.GetEnquiry(ctx, enquiryID)
	if err != nil || enquiry.Status != "canvassing" {
		return
	}
	slots, err := h.q.GetEnquiryActivities(ctx, enquiryID)
	if err != nil || len(slots) == 0 {
		return
	}
	responses, err := h.q.GetResponsesForEnquiry(ctx, enquiryID)
	if err != nil {
		return
	}
	availableIDs := map[uuid.UUID]bool{}
	for _, r := range responses {
		if r.Response == "available" {
			availableIDs[r.InstructorID] = true
		}
	}
	for _, slot := range slots {
		covered := false
		for instrID := range availableIDs {
			qual, err := h.q.GetInstructorQualificationForActivity(ctx, db.GetInstructorQualificationForActivityParams{
				InstructorID: instrID,
				ActivityID:   slot.ActivityID,
			})
			if err == nil && (qual.Level == "basic" || qual.Level == "supervising") {
				covered = true
				break
			}
		}
		if !covered {
			return
		}
	}
	if _, err := h.q.UpdateEnquiryStatus(ctx, db.UpdateEnquiryStatusParams{
		ID:     enquiryID,
		Status: "staffable",
	}); err != nil {
		slog.Error("failed to transition enquiry to staffable", "enquiry_id", enquiryID, "err", err)
	}
}

func (h *Handler) SubmitPoll(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid token")
		return
	}
	poll, err := h.q.GetPollByToken(r.Context(), token)
	if err != nil {
		writeError(w, http.StatusNotFound, "poll not found or expired")
		return
	}
	if poll.Status == "expired" || (poll.ExpiresAt.Valid && poll.ExpiresAt.Time.Before(time.Now())) {
		writeError(w, http.StatusGone, "this link has expired")
		return
	}
	if poll.Status == "responded" {
		writeError(w, http.StatusConflict, "already responded to this poll")
		return
	}
	var body struct {
		Response               string  `json:"response"`
		WillingToDualSupervise *bool   `json:"willing_to_dual_supervise"`
		Notes                  *string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Response == "" {
		writeError(w, http.StatusBadRequest, "response is required")
		return
	}
	if body.Response != "available" && body.Response != "maybe" && body.Response != "unavailable" {
		writeError(w, http.StatusBadRequest, "response must be 'available', 'maybe', or 'unavailable'")
		return
	}
	_, err = h.q.CreateResponse(r.Context(), db.CreateResponseParams{
		PollID:                 poll.ID,
		Response:               body.Response,
		WillingToDualSupervise: body.WillingToDualSupervise,
		Notes:                  body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save response")
		return
	}
	_, _ = h.q.UpdatePollStatus(r.Context(), db.UpdatePollStatusParams{
		ID:     poll.ID,
		Status: "responded",
	})
	go h.tryTransitionToStaffable(context.Background(), poll.EnquiryID)
	writeJSON(w, http.StatusOK, map[string]string{"message": "response recorded"})
}
