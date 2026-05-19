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
	"github.com/martinrenvoize/belay/internal/db"
	"github.com/martinrenvoize/belay/internal/notify"
	"github.com/martinrenvoize/belay/internal/staffing"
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

	// Fetch all qualifications for this instructor at once.
	qualRows, _ := h.q.GetQualificationsByInstructor(r.Context(), poll.InstructorID)
	qualByActivity := make(map[uuid.UUID]string, len(qualRows))
	for _, q := range qualRows {
		qualByActivity[q.ActivityID] = q.Level
	}

	activities := make([]activityWithQualification, 0, len(rows))
	for _, row := range rows {
		awq := activityWithQualification{GetEnquiryActivitiesRow: row}
		if level, ok := qualByActivity[row.ActivityID]; ok {
			awq.QualificationLevel = &level
		}
		activities = append(activities, awq)
	}

	// Ask dual-supervise question only if there are overlapping slots and the
	// instructor holds supervising qualification for both activities in at least one pair.
	askDualSupervise := false
	if len(rows) > 1 {
		slots := make([]staffing.ActivitySlot, len(rows))
		for i, r := range rows {
			slots[i] = staffing.ActivitySlot{
				ID:         r.ID,
				ActivityID: r.ActivityID,
				StartTime:  r.StartTime.Time,
				EndTime:    r.EndTime.Time,
			}
		}
		instrQuals := make([]staffing.Qualification, 0, len(qualRows))
		for _, q := range qualRows {
			instrQuals = append(instrQuals, staffing.Qualification{
				InstructorID: poll.InstructorID,
				ActivityID:   q.ActivityID,
				Level:        staffing.QualLevel(q.Level),
			})
		}
		for _, pair := range staffing.OverlappingSlots(slots) {
			if staffing.InstructorCanDualSupervise(poll.InstructorID, pair[0], pair[1], instrQuals) {
				askDualSupervise = true
				break
			}
		}
	}

	writeJSON(w, http.StatusOK, pollDetailResponse{
		GetPollByTokenRow: poll,
		Enquiry:           &enquiry,
		Activities:        activities,
		AskDualSupervise:  askDualSupervise,
	})
}

// tryTransitionToStaffable checks whether all activity slots can be covered by
// the available poll responses, using the staffing package's IsEnquiryCovered
// logic. If covered, advances the enquiry from "canvassing" to "staffable".
func (h *Handler) tryTransitionToStaffable(ctx context.Context, enquiryID uuid.UUID) {
	enquiry, err := h.q.GetEnquiry(ctx, enquiryID)
	if err != nil || enquiry.Status != "canvassing" {
		return
	}
	activityRows, err := h.q.GetEnquiryActivities(ctx, enquiryID)
	if err != nil || len(activityRows) == 0 {
		return
	}

	// Convert DB rows to staffing types.
	slots := make([]staffing.ActivitySlot, len(activityRows))
	for i, r := range activityRows {
		slots[i] = staffing.ActivitySlot{
			ID:         r.ID,
			ActivityID: r.ActivityID,
			StartTime:  r.StartTime.Time,
			EndTime:    r.EndTime.Time,
		}
	}

	// Qualifications for all instructors who responded available.
	qualRows, err := h.q.GetQualificationsForEnquiryRespondents(ctx, enquiryID)
	if err != nil {
		return
	}
	availableQuals := make([]staffing.Qualification, len(qualRows))
	for i, q := range qualRows {
		availableQuals[i] = staffing.Qualification{
			InstructorID: q.InstructorID,
			ActivityID:   q.ActivityID,
			Level:        staffing.QualLevel(q.Level),
		}
	}

	// Fetch qual rules for all activities in this enquiry.
	activityIDs := make([]uuid.UUID, len(activityRows))
	for i, r := range activityRows {
		activityIDs[i] = r.ActivityID
	}
	ruleRows, err := h.q.GetQualRulesForActivities(ctx, activityIDs)
	if err != nil {
		return
	}
	rulesMap := buildActivityRulesMap(activityRows, ruleRows)

	// Check Option A: station-based coverage for each slot.
	// Check Option B: dual supervision for overlapping slot pairs.
	responses, err := h.q.GetResponsesForEnquiry(ctx, enquiryID)
	if err != nil {
		return
	}

	overlappingPairs := staffing.OverlappingSlots(slots)

	// Build dual supervision candidates from willing instructors.
	var synthAssignments []staffing.Assignment
	var synthDualSupervisions []staffing.DualSupervision
	for _, resp := range responses {
		if resp.Response != "available" || resp.WillingToDualSupervise == nil || !*resp.WillingToDualSupervise {
			continue
		}
		for _, pair := range overlappingPairs {
			if !staffing.InstructorCanDualSupervise(resp.InstructorID, pair[0], pair[1], availableQuals) {
				continue
			}
			synthDualSupervisions = append(synthDualSupervisions, staffing.DualSupervision{
				InstructorID: resp.InstructorID,
				SlotID1:      pair[0].ID,
				SlotID2:      pair[1].ID,
			})
			synthAssignments = append(synthAssignments,
				staffing.Assignment{InstructorID: resp.InstructorID, SlotID: pair[0].ID, Role: staffing.RoleDualSupervisor},
				staffing.Assignment{InstructorID: resp.InstructorID, SlotID: pair[1].ID, Role: staffing.RoleDualSupervisor},
			)
			for _, other := range responses {
				if other.InstructorID == resp.InstructorID || other.Response != "available" {
					continue
				}
				synthAssignments = append(synthAssignments,
					staffing.Assignment{InstructorID: other.InstructorID, SlotID: pair[0].ID, Role: staffing.RoleAssistant},
					staffing.Assignment{InstructorID: other.InstructorID, SlotID: pair[1].ID, Role: staffing.RoleAssistant},
				)
			}
		}
	}

	// All slots must be coverable via station rules or dual supervision.
	for _, slot := range slots {
		rules := rulesMap[slot.ActivityID]
		if staffing.CanCoverActivity(slot.ActivityID, availableQuals, rules) {
			continue
		}
		if staffing.IsSlotCovered(slot, slots, synthAssignments, availableQuals, synthDualSupervisions) {
			continue
		}
		return
	}
	if _, err := h.q.UpdateEnquiryStatus(ctx, db.UpdateEnquiryStatusParams{
		ID:     enquiryID,
		Status: "staffable",
	}); err != nil {
		slog.Error("failed to transition enquiry to staffable", "enquiry_id", enquiryID, "err", err)
		return
	}
	org, err := h.q.GetFirstOrganisation(ctx)
	if err != nil || !org.NotifyOnStaffable {
		return
	}
	adminURL := fmt.Sprintf("%s/admin/enquiries/%s", h.cfg.BaseURL, enquiryID)
	h.notifyCoordinators(ctx, notify.Message{
		Subject: fmt.Sprintf("Enquiry staffable: %s on %s", enquiry.GroupName, enquiry.RequestedDate.Time.Format("2 Jan 2006")),
		Body: fmt.Sprintf(
			"Good news — the enquiry from %s (%s on %s) now has enough instructor coverage to confirm.\n\nReview and confirm here:\n%s",
			enquiry.GroupName, enquiry.GroupName, enquiry.RequestedDate.Time.Format("2 Jan 2006"), adminURL,
		),
	})
}

func (h *Handler) AdminUpdatePollResponse(w http.ResponseWriter, r *http.Request) {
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
	if err != nil {
		writeError(w, http.StatusNotFound, "poll not found")
		return
	}
	if poll.EnquiryID != enquiryID {
		writeError(w, http.StatusNotFound, "poll not found")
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

	_, getErr := h.q.GetResponseByPoll(r.Context(), pollID)
	if getErr != nil {
		// No existing response — create one.
		created, err := h.q.CreateResponse(r.Context(), db.CreateResponseParams{
			PollID:                 pollID,
			Response:               body.Response,
			WillingToDualSupervise: body.WillingToDualSupervise,
			Notes:                  body.Notes,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save response")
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

	updated, err := h.q.UpdateResponse(r.Context(), db.UpdateResponseParams{
		PollID:                 pollID,
		Response:               body.Response,
		WillingToDualSupervise: body.WillingToDualSupervise,
		Notes:                  body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update response")
		return
	}
	_, _ = h.q.UpdatePollStatus(r.Context(), db.UpdatePollStatusParams{
		ID:     pollID,
		Status: "responded",
	})
	go h.tryTransitionToStaffable(context.Background(), poll.EnquiryID)
	writeJSON(w, http.StatusOK, updated)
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

// buildActivityRulesMap constructs a map from activity ID to ActivityRules,
// combining stations_count from enquiry activity rows with the configured qual rules.
func buildActivityRulesMap(
	activityRows []db.GetEnquiryActivitiesRow,
	ruleRows []db.ActivityQualificationRule,
) map[uuid.UUID]staffing.ActivityRules {
	// Index rule rows by activity ID.
	rulesByActivity := make(map[uuid.UUID][]db.ActivityQualificationRule)
	for _, r := range ruleRows {
		rulesByActivity[r.ActivityID] = append(rulesByActivity[r.ActivityID], r)
	}

	result := make(map[uuid.UUID]staffing.ActivityRules, len(activityRows))
	for _, a := range activityRows {
		qualRules := make(map[staffing.QualLevel]staffing.QualRule)
		for _, r := range rulesByActivity[a.ActivityID] {
			qualRules[staffing.QualLevel(r.QualificationLevel)] = staffing.QualRule{
				DirectStations:        int(r.DirectStations),
				MaxSupervisedTrainees: int(r.MaxSupervisedTrainees),
			}
		}
		result[a.ActivityID] = staffing.ActivityRules{
			StationsCount: int(a.StationsCount),
			QualRules:     qualRules,
		}
	}
	return result
}
