package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/martinrenvoize/belay/internal/db"
	"github.com/martinrenvoize/belay/internal/notify"
)

func parseDateParam(s string) (pgtype.Date, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

// parseDatetimeField parses a datetime string in either RFC3339 or datetime-local
// (YYYY-MM-DDTHH:MM) format, treating the local format as UTC.
func parseDatetimeField(s string) (pgtype.Timestamptz, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return pgtype.Timestamptz{Time: t.UTC(), Valid: true}, nil
		}
	}
	return pgtype.Timestamptz{}, fmt.Errorf("invalid datetime: %q", s)
}

// resolveOrg fetches the single organisation record, writing a 503 if none exists yet.
func (h *Handler) resolveOrg(w http.ResponseWriter, r *http.Request) (db.Organisation, bool) {
	org, err := h.q.GetFirstOrganisation(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "organisation not configured — run migrations")
		return db.Organisation{}, false
	}
	return org, true
}

func (h *Handler) resolveOrgID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	org, ok := h.resolveOrg(w, r)
	return org.ID, ok
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// --- Sites ---

func (h *Handler) ListSites(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	sites, err := h.q.ListSites(r.Context(), orgID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list sites")
		return
	}
	writeJSON(w, http.StatusOK, sites)
}

func (h *Handler) CreateSite(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name    string  `json:"name"`
		Address *string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	site, err := h.q.CreateSite(r.Context(), db.CreateSiteParams{
		OrganisationID: orgID,
		Name:           body.Name,
		Address:        body.Address,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create site")
		return
	}
	writeJSON(w, http.StatusCreated, site)
}

func (h *Handler) DeleteSite(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.q.DeleteSite(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete site")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateSite(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		Name    string  `json:"name"`
		Address *string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	site, err := h.q.UpdateSite(r.Context(), db.UpdateSiteParams{
		ID:      id,
		Name:    body.Name,
		Address: body.Address,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update site")
		return
	}
	writeJSON(w, http.StatusOK, site)
}

// --- Activities ---

func (h *Handler) ListActivities(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	activities, err := h.q.ListActivities(r.Context(), orgID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list activities")
		return
	}
	writeJSON(w, http.StatusOK, activities)
}

func (h *Handler) CreateActivity(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name                 string  `json:"name"`
		Description          *string `json:"description"`
		MinInstructors       int32   `json:"min_instructors"`
		PreferredInstructors int32   `json:"preferred_instructors"`
		MaxParticipants      *int32  `json:"max_participants"`
		StationsCount        int32   `json:"stations_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if body.MinInstructors < 1 {
		body.MinInstructors = 1
	}
	if body.PreferredInstructors < body.MinInstructors {
		body.PreferredInstructors = body.MinInstructors
	}
	if body.StationsCount < 1 {
		body.StationsCount = 1
	}
	activity, err := h.q.CreateActivity(r.Context(), db.CreateActivityParams{
		OrganisationID:       orgID,
		Name:                 body.Name,
		Description:          body.Description,
		MinInstructors:       body.MinInstructors,
		PreferredInstructors: body.PreferredInstructors,
		MaxParticipants:      body.MaxParticipants,
		StationsCount:        body.StationsCount,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create activity")
		return
	}
	writeJSON(w, http.StatusCreated, activity)
}

func (h *Handler) UpdateActivity(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		Name                 string  `json:"name"`
		Description          *string `json:"description"`
		MinInstructors       int32   `json:"min_instructors"`
		PreferredInstructors int32   `json:"preferred_instructors"`
		MaxParticipants      *int32  `json:"max_participants"`
		StationsCount        int32   `json:"stations_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if body.MinInstructors < 1 {
		body.MinInstructors = 1
	}
	if body.PreferredInstructors < body.MinInstructors {
		body.PreferredInstructors = body.MinInstructors
	}
	if body.StationsCount < 1 {
		body.StationsCount = 1
	}
	activity, err := h.q.UpdateActivity(r.Context(), db.UpdateActivityParams{
		ID:                   id,
		Name:                 body.Name,
		Description:          body.Description,
		MinInstructors:       body.MinInstructors,
		PreferredInstructors: body.PreferredInstructors,
		MaxParticipants:      body.MaxParticipants,
		StationsCount:        body.StationsCount,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update activity")
		return
	}
	writeJSON(w, http.StatusOK, activity)
}

func (h *Handler) ListActivitySites(w http.ResponseWriter, r *http.Request) {
	activityID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	sites, err := h.q.ListSitesForActivity(r.Context(), activityID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list activity sites")
		return
	}
	if sites == nil {
		sites = []db.Site{}
	}
	writeJSON(w, http.StatusOK, sites)
}

func (h *Handler) AddActivitySite(w http.ResponseWriter, r *http.Request) {
	activityID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "site_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid site id")
		return
	}
	if err := h.q.AddActivitySite(r.Context(), db.AddActivitySiteParams{
		ActivityID: activityID,
		SiteID:     siteID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add activity site")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RemoveActivitySite(w http.ResponseWriter, r *http.Request) {
	activityID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "site_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid site id")
		return
	}
	if err := h.q.RemoveActivitySite(r.Context(), db.RemoveActivitySiteParams{
		ActivityID: activityID,
		SiteID:     siteID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove activity site")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Instructors ---

type instructorDetail struct {
	db.Instructor
	Qualifications    []db.GetQualificationsByInstructorRow `json:"qualifications"`
	ActivitySites     []db.ListInstructorActivitySitesRow   `json:"activity_sites"`
}

func (h *Handler) ListInstructors(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	// Default to active=true; pass ?active=false to list deactivated instructors.
	active := true
	if r.URL.Query().Get("active") == "false" {
		active = false
	}
	instructors, err := h.q.ListInstructors(r.Context(), db.ListInstructorsParams{
		OrganisationID: orgID,
		Column2:        active,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list instructors")
		return
	}
	writeJSON(w, http.StatusOK, instructors)
}

func (h *Handler) CreateInstructor(w http.ResponseWriter, r *http.Request) {
	orgID, ok := h.resolveOrgID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name                string  `json:"name"`
		Email               string  `json:"email"`
		Phone               *string `json:"phone"`
		TelegramChatID      *string `json:"telegram_chat_id"`
		NotificationChannel string  `json:"notification_channel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" || body.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}
	if body.NotificationChannel == "" {
		body.NotificationChannel = "email"
	}
	instructor, err := h.q.CreateInstructor(r.Context(), db.CreateInstructorParams{
		OrganisationID:      orgID,
		Name:                body.Name,
		Email:               body.Email,
		Phone:               body.Phone,
		TelegramChatID:      body.TelegramChatID,
		NotificationChannel: body.NotificationChannel,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "an instructor with that email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create instructor")
		return
	}
	// Provision a calendar token so the instructor can subscribe immediately.
	_, _ = h.q.GetOrCreateCalendarToken(r.Context(), instructor.ID)

	// Send a welcome email with a 7-day magic link so the instructor can log in at their convenience.
	var warning string
	welcomeLink, err := h.q.CreateMagicLink(r.Context(), db.CreateMagicLinkParams{
		Email:     instructor.Email,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(7 * 24 * time.Hour), Valid: true},
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to create welcome magic link", "err", err, "email", instructor.Email)
		warning = "Instructor created, but the welcome email could not be sent."
	} else {
		verifyURL := fmt.Sprintf("%s/api/auth/verify/%s", h.cfg.BaseURL, welcomeLink.Token)
		msg := notify.Message{
			Subject: "Welcome to Belay",
			Body: fmt.Sprintf(
				"Hi %s,\n\nYou've been added as an instructor on Belay.\n\nClick the link below to sign in for the first time:\n\n%s\n\nThis link expires in 7 days. After that, you can always request a new sign-in link from the login page.\n\nYou'll be notified when you're needed to help staff upcoming activity days.",
				instructor.Name, verifyURL,
			),
		}
		if err := h.notifier.Send(r.Context(), "email", instructor.Email, instructor.Name, msg); err != nil {
			slog.ErrorContext(r.Context(), "failed to send welcome email", "err", err, "email", instructor.Email)
			warning = "Instructor created, but the welcome email could not be sent."
		}
	}

	type createInstructorResponse struct {
		db.Instructor
		Warning string `json:"warning,omitempty"`
	}
	writeJSON(w, http.StatusCreated, createInstructorResponse{Instructor: instructor, Warning: warning})
}

func (h *Handler) GetInstructorDetail(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	instructor, err := h.q.GetInstructor(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "instructor not found")
		return
	}
	qualifications, _ := h.q.GetQualificationsByInstructor(r.Context(), id)
	if qualifications == nil {
		qualifications = []db.GetQualificationsByInstructorRow{}
	}
	activitySites, _ := h.q.ListInstructorActivitySites(r.Context(), id)
	if activitySites == nil {
		activitySites = []db.ListInstructorActivitySitesRow{}
	}
	writeJSON(w, http.StatusOK, instructorDetail{
		Instructor:    instructor,
		Qualifications: qualifications,
		ActivitySites:  activitySites,
	})
}

func (h *Handler) UpdateInstructor(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		Name                string  `json:"name"`
		Email               string  `json:"email"`
		Phone               *string `json:"phone"`
		TelegramChatID      *string `json:"telegram_chat_id"`
		NotificationChannel string  `json:"notification_channel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" || body.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}
	instructor, err := h.q.UpdateInstructor(r.Context(), db.UpdateInstructorParams{
		ID:                  id,
		Name:                body.Name,
		Email:               body.Email,
		Phone:               body.Phone,
		TelegramChatID:      body.TelegramChatID,
		NotificationChannel: body.NotificationChannel,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "an instructor with that email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update instructor")
		return
	}
	writeJSON(w, http.StatusOK, instructor)
}

func (h *Handler) UpsertQualification(w http.ResponseWriter, r *http.Request) {
	instructorID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instructor id")
		return
	}
	activityID, err := uuid.Parse(chi.URLParam(r, "activity_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	var body struct {
		Level       string `json:"level"`
		QualifiedAt string `json:"qualified_at"`
		ExpiresAt   string `json:"expires_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Level == "" || body.QualifiedAt == "" {
		writeError(w, http.StatusBadRequest, "level and qualified_at are required")
		return
	}
	qualifiedAt, err := parseDateParam(body.QualifiedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid qualified_at format (expected YYYY-MM-DD)")
		return
	}
	var expiresAt pgtype.Date
	if body.ExpiresAt != "" {
		expiresAt, err = parseDateParam(body.ExpiresAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid expires_at format (expected YYYY-MM-DD)")
			return
		}
	}
	qual, err := h.q.UpsertQualification(r.Context(), db.UpsertQualificationParams{
		InstructorID: instructorID,
		ActivityID:   activityID,
		Level:        body.Level,
		QualifiedAt:  qualifiedAt,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save qualification")
		return
	}
	writeJSON(w, http.StatusOK, qual)
}

func (h *Handler) DeleteQualification(w http.ResponseWriter, r *http.Request) {
	instructorID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instructor id")
		return
	}
	activityID, err := uuid.Parse(chi.URLParam(r, "activity_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	if err := h.q.DeleteQualification(r.Context(), db.DeleteQualificationParams{
		InstructorID: instructorID,
		ActivityID:   activityID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete qualification")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeactivateInstructor(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	instructor, err := h.q.DeactivateInstructor(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "instructor not found")
		return
	}
	writeJSON(w, http.StatusOK, instructor)
}

func (h *Handler) AddInstructorActivitySite(w http.ResponseWriter, r *http.Request) {
	instructorID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instructor id")
		return
	}
	activityID, err := uuid.Parse(chi.URLParam(r, "activity_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "site_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid site id")
		return
	}
	if err := h.q.AddInstructorActivitySite(r.Context(), db.AddInstructorActivitySiteParams{
		InstructorID: instructorID,
		ActivityID:   activityID,
		SiteID:       siteID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add instructor activity site")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RemoveInstructorActivitySite(w http.ResponseWriter, r *http.Request) {
	instructorID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instructor id")
		return
	}
	activityID, err := uuid.Parse(chi.URLParam(r, "activity_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "site_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid site id")
		return
	}
	if err := h.q.RemoveInstructorActivitySite(r.Context(), db.RemoveInstructorActivitySiteParams{
		InstructorID: instructorID,
		ActivityID:   activityID,
		SiteID:       siteID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove instructor activity site")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Organisation settings ---

func (h *Handler) GetOrgSettings(w http.ResponseWriter, r *http.Request) {
	org, ok := h.resolveOrg(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, org)
}

func (h *Handler) UpdateOrgSettings(w http.ResponseWriter, r *http.Request) {
	org, ok := h.resolveOrg(w, r)
	if !ok {
		return
	}
	var body struct {
		AutoCanvassing     bool    `json:"auto_canvassing"`
		EnquiryFormInfo    *string `json:"enquiry_form_info"`
		NotifyOnStaffable  bool    `json:"notify_on_staffable"`
		NotifyOnPollExpiry bool    `json:"notify_on_poll_expiry"`
		TermsUrl           *string `json:"terms_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	updated, err := h.q.UpdateOrganisationSettings(r.Context(), db.UpdateOrganisationSettingsParams{
		ID:                 org.ID,
		AutoCanvassing:     body.AutoCanvassing,
		EnquiryFormInfo:    body.EnquiryFormInfo,
		NotifyOnStaffable:  body.NotifyOnStaffable,
		NotifyOnPollExpiry: body.NotifyOnPollExpiry,
		TermsUrl:           body.TermsUrl,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update settings")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) GetPublicSettings(w http.ResponseWriter, r *http.Request) {
	org, ok := h.resolveOrg(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enquiry_form_info": org.EnquiryFormInfo,
		"terms_url":         org.TermsUrl,
	})
}

// --- Enquiry activity slots (admin) ---

func (h *Handler) AddEnquiryActivitySlot(w http.ResponseWriter, r *http.Request) {
	enquiryID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid enquiry id")
		return
	}
	var body struct {
		ActivityID       string  `json:"activity_id"`
		SiteID           *string `json:"site_id"`
		StartTime        *string `json:"start_time"`
		EndTime          *string `json:"end_time"`
		ParticipantCount int32   `json:"participant_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ActivityID == "" {
		writeError(w, http.StatusBadRequest, "activity_id is required")
		return
	}
	activityID, err := uuid.Parse(body.ActivityID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity_id")
		return
	}
	params := db.AddEnquiryActivityParams{
		EnquiryID:        enquiryID,
		ActivityID:       activityID,
		ParticipantCount: body.ParticipantCount,
	}
	if body.SiteID != nil {
		if id, err := uuid.Parse(*body.SiteID); err == nil {
			params.SiteID = uuid.NullUUID{UUID: id, Valid: true}
		}
	}
	if body.StartTime != nil {
		if ts, err := parseDatetimeField(*body.StartTime); err == nil {
			params.StartTime = ts
		}
	}
	if body.EndTime != nil {
		if ts, err := parseDatetimeField(*body.EndTime); err == nil {
			params.EndTime = ts
		}
	}
	if params.StartTime.Valid && params.EndTime.Valid && !params.EndTime.Time.After(params.StartTime.Time) {
		writeError(w, http.StatusBadRequest, "end_time must be after start_time")
		return
	}
	slot, err := h.q.AddEnquiryActivity(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add activity slot")
		return
	}
	writeJSON(w, http.StatusCreated, slot)
}

func (h *Handler) UpdateEnquiryActivitySlot(w http.ResponseWriter, r *http.Request) {
	slotID, err := uuid.Parse(chi.URLParam(r, "slot_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid slot id")
		return
	}
	var body struct {
		SiteID           *string `json:"site_id"`
		StartTime        *string `json:"start_time"`
		EndTime          *string `json:"end_time"`
		ParticipantCount int32   `json:"participant_count"`
		Message          *string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	params := db.UpdateEnquiryActivityParams{
		ID:               slotID,
		ParticipantCount: body.ParticipantCount,
	}
	if body.SiteID != nil {
		if id, err := uuid.Parse(*body.SiteID); err == nil {
			params.SiteID = uuid.NullUUID{UUID: id, Valid: true}
		}
	}
	if body.StartTime != nil {
		if ts, err := parseDatetimeField(*body.StartTime); err == nil {
			params.StartTime = ts
		}
	}
	if body.EndTime != nil {
		if ts, err := parseDatetimeField(*body.EndTime); err == nil {
			params.EndTime = ts
		}
	}
	if params.StartTime.Valid && params.EndTime.Valid && !params.EndTime.Time.After(params.StartTime.Time) {
		writeError(w, http.StatusBadRequest, "end_time must be after start_time")
		return
	}
	slot, err := h.q.UpdateEnquiryActivity(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update activity slot")
		return
	}
	// Optionally notify the enquiree of the change.
	if body.Message != nil && *body.Message != "" {
		enquiry, err := h.q.GetEnquiry(r.Context(), slot.EnquiryID)
		if err == nil {
			msg := notify.Message{
				Subject: "Update to your Belay enquiry",
				Body:    fmt.Sprintf("Hi %s,\n\nThere's an update to your enquiry:\n\n%s\n\nIf you have any questions, just reply to this email.", enquiry.ContactName, *body.Message),
			}
			if err := h.notifier.Send(r.Context(), "email", enquiry.ContactEmail, enquiry.ContactName, msg); err != nil {
				slog.Error("failed to send slot update notification", "err", err)
			}
		}
	}
	writeJSON(w, http.StatusOK, slot)
}

func (h *Handler) DeleteEnquiryActivitySlot(w http.ResponseWriter, r *http.Request) {
	slotID, err := uuid.Parse(chi.URLParam(r, "slot_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid slot id")
		return
	}
	if err := h.q.DeleteEnquiryActivity(r.Context(), slotID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete activity slot")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Booking assignments (admin) ---

func (h *Handler) AddBookingAssignment(w http.ResponseWriter, r *http.Request) {
	enquiryID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid enquiry id")
		return
	}
	booking, err := h.q.GetBookingByEnquiry(r.Context(), enquiryID)
	if err != nil {
		writeError(w, http.StatusNotFound, "booking not found for this enquiry")
		return
	}
	var body struct {
		EnquiryActivityID string `json:"enquiry_activity_id"`
		InstructorID      string `json:"instructor_id"`
		Role              string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
		body.EnquiryActivityID == "" || body.InstructorID == "" || body.Role == "" {
		writeError(w, http.StatusBadRequest, "enquiry_activity_id, instructor_id and role are required")
		return
	}
	slotID, err := uuid.Parse(body.EnquiryActivityID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid enquiry_activity_id")
		return
	}
	instrID, err := uuid.Parse(body.InstructorID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instructor_id")
		return
	}

	// Validate role against qualification level.
	slot, err := h.q.GetEnquiryActivity(r.Context(), slotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "activity slot not found")
		return
	}
	switch body.Role {
	case "lead":
		qual, err := h.q.GetInstructorQualificationForActivity(r.Context(), db.GetInstructorQualificationForActivityParams{
			InstructorID: instrID,
			ActivityID:   slot.ActivityID,
		})
		if err != nil || (qual.Level != "basic" && qual.Level != "supervising") {
			writeError(w, http.StatusBadRequest, "lead role requires basic or supervising qualification for this activity")
			return
		}
	case "dual_supervisor":
		qual, err := h.q.GetInstructorQualificationForActivity(r.Context(), db.GetInstructorQualificationForActivityParams{
			InstructorID: instrID,
			ActivityID:   slot.ActivityID,
		})
		if err != nil || qual.Level != "supervising" {
			writeError(w, http.StatusBadRequest, "dual_supervisor role requires supervising qualification for this activity")
			return
		}
		// A dual_supervision_assignments record must exist first.
		if _, err := h.q.GetDualSupervisionForBookingInstructorSlot(r.Context(), db.GetDualSupervisionForBookingInstructorSlotParams{
			BookingID:          booking.ID,
			InstructorID:       instrID,
			EnquiryActivityID1: slotID,
		}); err != nil {
			writeError(w, http.StatusBadRequest, "dual_supervisor role requires a dual supervision record — create one first")
			return
		}
	case "assistant":
		// Any qualification level is valid for assistant.
	default:
		writeError(w, http.StatusBadRequest, "role must be 'lead', 'assistant', or 'dual_supervisor'")
		return
	}

	// Overlap check: ensure the instructor isn't already assigned to a
	// temporally overlapping slot in this booking, unless they have a
	// dual_supervisor record covering both slots.
	if slot.StartTime.Valid && slot.EndTime.Valid {
		existing, err := h.q.GetInstructorAssignmentsForBooking(r.Context(), db.GetInstructorAssignmentsForBookingParams{
			BookingID:    booking.ID,
			InstructorID: instrID,
		})
		if err == nil {
			for _, ex := range existing {
				if !ex.StartTime.Valid || !ex.EndTime.Valid {
					continue
				}
				// Check temporal overlap.
				if slot.StartTime.Time.Before(ex.EndTime.Time) && ex.StartTime.Time.Before(slot.EndTime.Time) {
					// Overlap exists — check if covered by dual supervision.
					_, dsErr := h.q.GetDualSupervisionForBookingInstructorSlot(r.Context(), db.GetDualSupervisionForBookingInstructorSlotParams{
						BookingID:          booking.ID,
						InstructorID:       instrID,
						EnquiryActivityID1: slotID,
					})
					if dsErr != nil {
						writeError(w, http.StatusConflict, "instructor already has an overlapping assignment in this booking; create a dual supervision record first")
						return
					}
				}
			}
		}
	}

	assignment, err := h.q.AddAssignment(r.Context(), db.AddAssignmentParams{
		BookingID:         booking.ID,
		EnquiryActivityID: slotID,
		InstructorID:      instrID,
		Role:              body.Role,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "this instructor is already assigned to this slot")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to add assignment")
		return
	}
	writeJSON(w, http.StatusCreated, assignment)
}

func (h *Handler) AddDualSupervision(w http.ResponseWriter, r *http.Request) {
	enquiryID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid enquiry id")
		return
	}
	booking, err := h.q.GetBookingByEnquiry(r.Context(), enquiryID)
	if err != nil {
		writeError(w, http.StatusNotFound, "booking not found for this enquiry")
		return
	}
	var body struct {
		InstructorID       string `json:"instructor_id"`
		EnquiryActivityID1 string `json:"enquiry_activity_id_1"`
		EnquiryActivityID2 string `json:"enquiry_activity_id_2"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
		body.InstructorID == "" || body.EnquiryActivityID1 == "" || body.EnquiryActivityID2 == "" {
		writeError(w, http.StatusBadRequest, "instructor_id, enquiry_activity_id_1 and enquiry_activity_id_2 are required")
		return
	}
	instrID, err := uuid.Parse(body.InstructorID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instructor_id")
		return
	}
	slotID1, err := uuid.Parse(body.EnquiryActivityID1)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid enquiry_activity_id_1")
		return
	}
	slotID2, err := uuid.Parse(body.EnquiryActivityID2)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid enquiry_activity_id_2")
		return
	}

	// Instructor must hold supervising qualification for both activities.
	slot1, err := h.q.GetEnquiryActivity(r.Context(), slotID1)
	if err != nil {
		writeError(w, http.StatusNotFound, "activity slot 1 not found")
		return
	}
	slot2, err := h.q.GetEnquiryActivity(r.Context(), slotID2)
	if err != nil {
		writeError(w, http.StatusNotFound, "activity slot 2 not found")
		return
	}
	qual1, err := h.q.GetInstructorQualificationForActivity(r.Context(), db.GetInstructorQualificationForActivityParams{
		InstructorID: instrID, ActivityID: slot1.ActivityID,
	})
	qual2, err2 := h.q.GetInstructorQualificationForActivity(r.Context(), db.GetInstructorQualificationForActivityParams{
		InstructorID: instrID, ActivityID: slot2.ActivityID,
	})
	if err != nil || err2 != nil || qual1.Level != "supervising" || qual2.Level != "supervising" {
		writeError(w, http.StatusBadRequest, "instructor must hold supervising qualification for both activities")
		return
	}

	ds, err := h.q.CreateDualSupervision(r.Context(), db.CreateDualSupervisionParams{
		BookingID:          booking.ID,
		InstructorID:       instrID,
		EnquiryActivityID1: slotID1,
		EnquiryActivityID2: slotID2,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "dual supervision record already exists for this instructor and booking")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create dual supervision record")
		return
	}
	writeJSON(w, http.StatusCreated, ds)
}

func (h *Handler) RemoveDualSupervision(w http.ResponseWriter, r *http.Request) {
	dsID, err := uuid.Parse(chi.URLParam(r, "ds_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid dual supervision id")
		return
	}
	if err := h.q.RemoveDualSupervision(r.Context(), dsID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove dual supervision record")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateBookingAssignment(w http.ResponseWriter, r *http.Request) {
	assignmentID, err := uuid.Parse(chi.URLParam(r, "assignment_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Role == "" {
		writeError(w, http.StatusBadRequest, "role is required")
		return
	}
	assignment, err := h.q.UpdateAssignment(r.Context(), db.UpdateAssignmentParams{
		ID:   assignmentID,
		Role: body.Role,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update assignment")
		return
	}
	writeJSON(w, http.StatusOK, assignment)
}

func (h *Handler) RemoveBookingAssignment(w http.ResponseWriter, r *http.Request) {
	assignmentID, err := uuid.Parse(chi.URLParam(r, "assignment_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	if err := h.q.RemoveAssignment(r.Context(), assignmentID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove assignment")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Activity qualification rules ---

func (h *Handler) GetActivityQualRules(w http.ResponseWriter, r *http.Request) {
	activityID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	rules, err := h.q.GetQualRulesForActivity(r.Context(), activityID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch qual rules")
		return
	}
	if rules == nil {
		rules = []db.ActivityQualificationRule{}
	}
	writeJSON(w, http.StatusOK, rules)
}

func (h *Handler) UpsertActivityQualRule(w http.ResponseWriter, r *http.Request) {
	activityID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	level := chi.URLParam(r, "level")
	if level != "supervising" && level != "basic" && level != "training" {
		writeError(w, http.StatusBadRequest, "level must be supervising, basic, or training")
		return
	}
	var body struct {
		DirectStations        int32 `json:"direct_stations"`
		MaxSupervisedTrainees int32 `json:"max_supervised_trainees"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if body.DirectStations < 0 {
		body.DirectStations = 0
	}
	if body.MaxSupervisedTrainees < 0 {
		body.MaxSupervisedTrainees = 0
	}
	rule, err := h.q.UpsertQualRule(r.Context(), db.UpsertQualRuleParams{
		ActivityID:            activityID,
		QualificationLevel:    level,
		DirectStations:        body.DirectStations,
		MaxSupervisedTrainees: body.MaxSupervisedTrainees,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save qual rule")
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

func (h *Handler) DeleteActivityQualRule(w http.ResponseWriter, r *http.Request) {
	activityID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity id")
		return
	}
	level := chi.URLParam(r, "level")
	if level != "supervising" && level != "basic" && level != "training" {
		writeError(w, http.StatusBadRequest, "level must be supervising, basic, or training")
		return
	}
	if err := h.q.DeleteQualRule(r.Context(), db.DeleteQualRuleParams{
		ActivityID:         activityID,
		QualificationLevel: level,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete qual rule")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
