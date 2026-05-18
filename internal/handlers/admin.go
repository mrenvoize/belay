package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/martinrenvoize/belay/internal/db"
)

func parseDateParam(s string) (pgtype.Date, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

// resolveOrgID fetches the single organisation record, writing a 503 if none exists yet.
func (h *Handler) resolveOrgID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	org, err := h.q.GetFirstOrganisation(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "organisation not configured — run migrations")
		return uuid.UUID{}, false
	}
	return org.ID, true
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
	activity, err := h.q.CreateActivity(r.Context(), db.CreateActivityParams{
		OrganisationID:       orgID,
		Name:                 body.Name,
		Description:          body.Description,
		MinInstructors:       body.MinInstructors,
		PreferredInstructors: body.PreferredInstructors,
		MaxParticipants:      body.MaxParticipants,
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
	activity, err := h.q.UpdateActivity(r.Context(), db.UpdateActivityParams{
		ID:                   id,
		Name:                 body.Name,
		Description:          body.Description,
		MinInstructors:       body.MinInstructors,
		PreferredInstructors: body.PreferredInstructors,
		MaxParticipants:      body.MaxParticipants,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update activity")
		return
	}
	writeJSON(w, http.StatusOK, activity)
}

// --- Instructors ---

type instructorDetail struct {
	db.Instructor
	Qualifications []db.GetQualificationsByInstructorRow `json:"qualifications"`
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
	writeJSON(w, http.StatusCreated, instructor)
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
	writeJSON(w, http.StatusOK, instructorDetail{
		Instructor:     instructor,
		Qualifications: qualifications,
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
