package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/martinrenvoize/belay/internal/config"
	"github.com/martinrenvoize/belay/internal/db"
	"github.com/martinrenvoize/belay/internal/notify"
)

type Handler struct {
	q        *db.Queries
	cfg      *config.Config
	notifier *notify.Dispatcher
}

func newDispatcher(cfg *config.Config) *notify.Dispatcher {
	emailNotifier := notify.NewEmailNotifier(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
	notifiers := []notify.Notifier{emailNotifier}
	if cfg.TelegramToken != "" {
		if tg, err := notify.NewTelegramNotifier(cfg.TelegramToken); err == nil {
			notifiers = append(notifiers, tg)
		} else {
			slog.Error("telegram notifier init failed", "err", err)
		}
	}
	return notify.NewDispatcher(notifiers...)
}

func NewRouter(pool *pgxpool.Pool, cfg *config.Config) http.Handler {
	h := &Handler{
		q:        db.New(pool),
		cfg:      cfg,
		notifier: newDispatcher(cfg),
	}

	r := chi.NewRouter()

	// Public routes
	r.Post("/auth/magic-link", h.RequestMagicLink)
	r.Get("/auth/verify/{token}", h.VerifyToken)
	r.Post("/auth/logout", h.Logout)
	r.Get("/settings", h.GetPublicSettings)
	r.Get("/sites", h.ListPublicSites)
	r.Get("/activities", h.ListPublicActivities)
	r.Post("/enquiries", h.CreateEnquiry)
	r.Get("/poll/{token}", h.GetPoll)
	r.Post("/poll/{token}", h.SubmitPoll)
	r.Get("/ical/{token}", h.InstructorCalendar)
	r.Get("/calendar/public.ics", h.PublicCalendar)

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
		r.Delete("/admin/sites/{id}", h.DeleteSite)

		r.Get("/admin/activities", h.ListActivities)
		r.Post("/admin/activities", h.CreateActivity)
		r.Put("/admin/activities/{id}", h.UpdateActivity)
		r.Get("/admin/activities/{id}/sites", h.ListActivitySites)
		r.Post("/admin/activities/{id}/sites/{site_id}", h.AddActivitySite)
		r.Delete("/admin/activities/{id}/sites/{site_id}", h.RemoveActivitySite)
		r.Get("/admin/activities/{id}/qual-rules", h.GetActivityQualRules)
		r.Put("/admin/activities/{id}/qual-rules/{level}", h.UpsertActivityQualRule)
		r.Delete("/admin/activities/{id}/qual-rules/{level}", h.DeleteActivityQualRule)

		r.Get("/admin/instructors", h.ListInstructors)
		r.Post("/admin/instructors", h.CreateInstructor)
		r.Get("/admin/instructors/{id}", h.GetInstructorDetail)
		r.Put("/admin/instructors/{id}", h.UpdateInstructor)
		r.Delete("/admin/instructors/{id}", h.DeactivateInstructor)
		r.Put("/admin/instructors/{id}/qualifications/{activity_id}", h.UpsertQualification)
		r.Delete("/admin/instructors/{id}/qualifications/{activity_id}", h.DeleteQualification)
		r.Post("/admin/instructors/{id}/qualifications/{activity_id}/sites/{site_id}", h.AddInstructorActivitySite)
		r.Delete("/admin/instructors/{id}/qualifications/{activity_id}/sites/{site_id}", h.RemoveInstructorActivitySite)

		r.Get("/admin/settings", h.GetOrgSettings)
		r.Put("/admin/settings", h.UpdateOrgSettings)

		r.Get("/admin/enquiries", h.ListEnquiries)
		r.Get("/admin/enquiries/{id}", h.GetEnquiryDetail)
		r.Post("/admin/enquiries/{id}/canvass", h.CanvassEnquiry)
		r.Post("/admin/enquiries/{id}/confirm", h.ConfirmEnquiry)
		r.Post("/admin/enquiries/{id}/decline", h.DeclineEnquiry)
		r.Post("/admin/enquiries/{id}/cancel", h.CancelEnquiry)
		r.Post("/admin/enquiries/{id}/polls/{poll_id}/chase", h.ChasePoll)
			r.Put("/admin/enquiries/{id}/polls/{poll_id}/response", h.AdminUpdatePollResponse)
		r.Post("/admin/enquiries/{id}/activities", h.AddEnquiryActivitySlot)
		r.Put("/admin/enquiries/{id}/activities/{slot_id}", h.UpdateEnquiryActivitySlot)
		r.Delete("/admin/enquiries/{id}/activities/{slot_id}", h.DeleteEnquiryActivitySlot)

		r.Post("/admin/enquiries/{id}/assignments", h.AddBookingAssignment)
		r.Put("/admin/enquiries/{id}/assignments/{assignment_id}", h.UpdateBookingAssignment)
		r.Delete("/admin/enquiries/{id}/assignments/{assignment_id}", h.RemoveBookingAssignment)

		r.Post("/admin/enquiries/{id}/dual-supervision", h.AddDualSupervision)
		r.Delete("/admin/enquiries/{id}/dual-supervision/{ds_id}", h.RemoveDualSupervision)
	})

	// Instructor-only routes
	r.Group(func(r chi.Router) {
		r.Use(h.RequireSession, h.RequireInstructor)
		r.Get("/instructor/me", h.InstructorMe)
		r.Put("/instructor/me", h.UpdateInstructorMe)
		r.Post("/instructor/me/telegram/connect", h.TelegramConnect)
		r.Get("/instructor/me/telegram/status", h.TelegramStatus)
		r.Get("/instructor/qualifications", h.InstructorQualifications)
		r.Get("/instructor/activities", h.InstructorActivities)
		r.Get("/instructor/bookings", h.InstructorBookings)
		r.Get("/instructor/polls", h.InstructorPolls)
		r.Put("/instructor/polls/{poll_id}", h.UpdateInstructorPollResponse)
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

// notifyCoordinators sends msg to every configured admin email address.
func (h *Handler) notifyCoordinators(ctx context.Context, msg notify.Message) {
	for _, email := range h.cfg.AdminEmails {
		if err := h.notifier.Send(ctx, "email", email, "", msg); err != nil {
			slog.Error("coordinator notification failed", "email", email, "err", err)
		}
	}
}

// instrContact returns the (channel, contactID) pair to use when notifying an instructor.
// For Telegram it returns the chat ID string; for email it returns the email address.
func instrContact(channel, email string, telegramChatID *string) (string, string) {
	if channel == "telegram" && telegramChatID != nil && *telegramChatID != "" {
		return "telegram", *telegramChatID
	}
	return "email", email
}

// StartBackgroundJobs launches poll expiry and reminder goroutines. Call once from main.
func StartBackgroundJobs(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) {
	q := db.New(pool)
	dispatcher := newDispatcher(cfg)

	// Expire overdue polls every 15 minutes.
	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := q.CleanExpiredTelegramTokens(ctx); err != nil {
					slog.Error("clean telegram tokens", "err", err)
				}
				expired, err := q.ExpirePolls(ctx)
				if err != nil {
					slog.Error("expire polls", "err", err)
					continue
				}
				// Notify coordinators for each enquiry still in canvassing after expiry.
				org, orgErr := q.GetFirstOrganisation(ctx)
				seen := map[string]bool{}
				for _, p := range expired {
					key := p.EnquiryID.String()
					if seen[key] {
						continue
					}
					seen[key] = true
					slog.Info("poll expired", "enquiry_id", p.EnquiryID, "instructor_id", p.InstructorID)
					if orgErr != nil || !org.NotifyOnPollExpiry {
						continue
					}
					enq, err := q.GetEnquiry(ctx, p.EnquiryID)
					if err != nil || enq.Status != "canvassing" {
						continue
					}
					adminURL := fmt.Sprintf("%s/admin/enquiries/%s", cfg.BaseURL, enq.ID)
					msg := notify.Message{
						Subject: fmt.Sprintf("Polls expired: %s on %s still needs instructors", enq.GroupName, enq.RequestedDate.Time.Format("2 Jan 2006")),
						Body: fmt.Sprintf(
							"One or more availability polls for %s (%s) have expired but the enquiry is not yet fully staffed.\n\nPlease review and consider chasing or re-canvassing:\n%s",
							enq.GroupName, enq.RequestedDate.Time.Format("2 Jan 2006"), adminURL,
						),
					}
					for _, email := range cfg.AdminEmails {
						if err := dispatcher.Send(ctx, "email", email, "", msg); err != nil {
							slog.Error("coordinator expiry notification failed", "email", email, "err", err)
						}
					}
				}
			}
		}
	}()

	// Send reminders for polls expiring within 24 hours, checked every hour.
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				polls, err := q.GetPollsExpiringWithin(ctx, pgtype.Interval{Microseconds: int64(24 * time.Hour / time.Microsecond), Valid: true})
				if err != nil {
					slog.Error("get expiring polls", "err", err)
					continue
				}
				for _, p := range polls {
					pollURL := fmt.Sprintf("%s/poll/%s", cfg.BaseURL, p.Token)
					msg := notify.Message{
						Subject: "Reminder: please respond to the availability request",
						Body: fmt.Sprintf(
							"Hi %s,\n\nThis is a reminder that we're still waiting for your availability response. The link expires soon.\n\nRespond here:\n%s",
							p.InstructorName, pollURL,
						),
					}
					contact, contactID := instrContact(p.NotificationChannel, p.InstructorEmail, p.TelegramChatID)
					if err := dispatcher.Send(ctx, contact, contactID, p.InstructorName, msg); err != nil {
						slog.Error("reminder send", "instructor_id", p.InstructorID, "err", err)
					}
				}
			}
		}
	}()

	if cfg.TelegramToken != "" && cfg.TelegramBotName != "" {
		go startTelegramBot(ctx, q, cfg)
	}
}

func startTelegramBot(ctx context.Context, q *db.Queries, cfg *config.Config) {
	tg, err := notify.NewTelegramNotifier(cfg.TelegramToken)
	if err != nil {
		slog.Error("telegram bot init", "err", err)
		return
	}
	slog.Info("telegram bot started", "username", tg.BotName())
	tg.StartLongPoll(ctx, func(chatID int64, token string) {
		chatIDStr := fmt.Sprintf("%d", chatID)
		instructorID, err := q.ConsumeTelegramConnectToken(ctx, token)
		if err != nil {
			_ = tg.Send(ctx, chatIDStr, "", notify.Message{
				Body: "This link has expired or is invalid. Please request a new one from the Belay app.",
			})
			return
		}
		if err := q.SetInstructorTelegramChatID(ctx, db.SetInstructorTelegramChatIDParams{
			ID:             instructorID,
			TelegramChatID: &chatIDStr,
		}); err != nil {
			slog.Error("set telegram chat id", "err", err, "instructor_id", instructorID)
			return
		}
		_ = tg.Send(ctx, chatIDStr, "", notify.Message{
			Body: "Connected! You'll now receive Belay availability polls and notifications here.",
		})
	})
}
