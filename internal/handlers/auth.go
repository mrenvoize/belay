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

func (h *Handler) RequestMagicLink(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Email == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return
	}

	isAdmin := h.cfg.IsAdminEmail(body.Email)
	var known bool
	if isAdmin {
		known = true
	} else {
		_, err := h.q.GetInstructorByEmail(r.Context(), body.Email)
		known = err == nil
	}

	if known {
		link, err := h.q.CreateMagicLink(r.Context(), db.CreateMagicLinkParams{
			Email:     body.Email,
			ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(15 * time.Minute), Valid: true},
		})
		if err != nil {
			slog.ErrorContext(r.Context(), "failed to create magic link", "err", err)
		} else {
			verifyURL := fmt.Sprintf("%s/api/auth/verify/%s", h.cfg.BaseURL, link.Token)
			msg := notify.Message{
				Subject: "Sign in to Belay",
				Body: fmt.Sprintf(
					"Click the link below to sign in to Belay:\n\n%s\n\nThis link expires in 15 minutes. If you did not request this, you can safely ignore it.",
					verifyURL,
				),
			}
			if err := h.notifier.Send(r.Context(), "email", body.Email, "", msg); err != nil {
				slog.ErrorContext(r.Context(), "failed to send magic link email", "err", err, "email", body.Email)
			}
		}
	}

	// Always 200 — never reveal whether the email is registered
	writeJSON(w, http.StatusOK, map[string]string{"message": "if your email is registered, a sign-in link is on its way"})
}

func (h *Handler) VerifyToken(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		http.Error(w, "invalid token", http.StatusBadRequest)
		return
	}

	link, err := h.q.GetMagicLinkByToken(r.Context(), token)
	if err != nil || link.Used || time.Now().After(link.ExpiresAt.Time) {
		http.Error(w, "this link is invalid or has expired", http.StatusBadRequest)
		return
	}

	if _, err := h.q.MarkMagicLinkUsed(r.Context(), link.ID); err != nil {
		slog.ErrorContext(r.Context(), "failed to mark magic link used", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	var role string
	var subjectID uuid.NullUUID
	var redirectTo string

	if h.cfg.IsAdminEmail(link.Email) {
		role = "admin"
		redirectTo = "/admin"
		// If the admin email also belongs to an instructor record, link it so
		// the admin can use the instructor portal with their own data.
		if instructor, err := h.q.GetInstructorByEmail(r.Context(), link.Email); err == nil {
			subjectID = uuid.NullUUID{UUID: instructor.ID, Valid: true}
		}
	} else {
		instructor, err := h.q.GetInstructorByEmail(r.Context(), link.Email)
		if err != nil {
			http.Error(w, "this link is invalid or has expired", http.StatusBadRequest)
			return
		}
		role = "instructor"
		subjectID = uuid.NullUUID{UUID: instructor.ID, Valid: true}
		redirectTo = "/instructor"
	}

	session, err := h.q.CreateSession(r.Context(), db.CreateSessionParams{
		Email:     link.Email,
		Role:      role,
		SubjectID: subjectID,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(30 * 24 * time.Hour), Valid: true},
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to create session", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "belay_session",
		Value:    session.Token.String(),
		Path:     "/",
		Expires:  session.ExpiresAt.Time,
		HttpOnly: true,
		Secure:   isSecure(h.cfg.BaseURL),
		SameSite: http.SameSiteStrictMode,
	})

	http.Redirect(w, r, redirectTo, http.StatusSeeOther)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	session := SessionFromContext(r.Context())

	type meResponse struct {
		Email string  `json:"email"`
		Role  string  `json:"role"`
		Name  *string `json:"name"`
	}

	resp := meResponse{
		Email: session.Email,
		Role:  session.Role,
	}

	if session.Role == "instructor" && session.SubjectID.Valid {
		instructor, err := h.q.GetInstructor(r.Context(), session.SubjectID.UUID)
		if err == nil {
			resp.Name = &instructor.Name
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("belay_session"); err == nil {
		if token, err := uuid.Parse(cookie.Value); err == nil {
			_ = h.q.DeleteSession(r.Context(), token)
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "belay_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isSecure(h.cfg.BaseURL),
		SameSite: http.SameSiteStrictMode,
	})

	writeJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}
