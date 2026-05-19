package handlers

import (
	"fmt"
	"net/http"

	"github.com/martinrenvoize/belay/internal/calendar"
)

func (h *Handler) PublicCalendar(w http.ResponseWriter, r *http.Request) {
	org, ok := h.resolveOrg(w, r)
	if !ok {
		return
	}

	rows, err := h.q.GetPublicConfirmedBookings(r.Context(), org.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load bookings")
		return
	}

	slots := make([]calendar.PublicSlot, 0, len(rows))
	for _, row := range rows {
		if !row.StartTime.Valid || !row.EndTime.Valid {
			continue
		}
		slots = append(slots, calendar.PublicSlot{
			UID:          fmt.Sprintf("public-%s@belay", row.SlotID),
			ActivityName: row.ActivityName,
			SiteName:     row.SiteName,
			StartTime:    row.StartTime.Time,
			EndTime:      row.EndTime.Time,
		})
	}

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="belay-calendar.ics"`)
	if err := calendar.WritePublic(w, org.Name+" – Bookings", slots); err != nil {
		// headers already sent; log only
		return
	}
}
