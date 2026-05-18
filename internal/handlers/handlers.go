package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/martinrenvoize/belay/internal/config"
	"github.com/martinrenvoize/belay/internal/db"
	"github.com/martinrenvoize/belay/internal/notify"
)

type Handler struct {
	q     *db.Queries
	cfg   *config.Config
	email *notify.EmailNotifier
}

func NewRouter(pool *pgxpool.Pool, cfg *config.Config) http.Handler {
	h := &Handler{
		q:     db.New(pool),
		cfg:   cfg,
		email: notify.NewEmailNotifier(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom),
	}

	r := chi.NewRouter()

	// Public auth routes
	r.Post("/auth/magic-link", h.RequestMagicLink)
	r.Get("/auth/verify/{token}", h.VerifyToken)
	r.Post("/auth/logout", h.Logout)

	// Requires valid session
	r.Group(func(r chi.Router) {
		r.Use(h.RequireSession)
		r.Get("/auth/me", h.Me)
	})

	// Admin-only routes
	r.Group(func(r chi.Router) {
		r.Use(h.RequireSession, h.RequireAdmin)

		r.Get("/admin/sites", h.ListSites)
		r.Post("/admin/sites", h.CreateSite)
		r.Put("/admin/sites/{id}", h.UpdateSite)

		r.Get("/admin/activities", h.ListActivities)
		r.Post("/admin/activities", h.CreateActivity)
		r.Put("/admin/activities/{id}", h.UpdateActivity)

		r.Get("/admin/instructors", h.ListInstructors)
		r.Post("/admin/instructors", h.CreateInstructor)
		r.Get("/admin/instructors/{id}", h.GetInstructorDetail)
		r.Put("/admin/instructors/{id}", h.UpdateInstructor)
		r.Delete("/admin/instructors/{id}", h.DeactivateInstructor)
	})

	// Instructor-only routes (placeholder for future handlers)
	r.Group(func(r chi.Router) {
		r.Use(h.RequireSession, h.RequireInstructor)
	})

	return r
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("json encode", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// isSecure reports whether the base URL uses HTTPS, used to set the Secure cookie flag.
func isSecure(baseURL string) bool {
	return strings.HasPrefix(baseURL, "https://")
}
