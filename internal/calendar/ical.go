package calendar

import (
	"fmt"
	"io"
	"time"

	ics "github.com/arran4/golang-ical"
	"github.com/google/uuid"
)

// BookingEvent represents a confirmed booking activity for the iCal feed.
type BookingEvent struct {
	BookingID         uuid.UUID
	EnquiryActivityID uuid.UUID
	ActivityNames     string
	SiteName          string
	GroupName         string
	ParticipantCount  int
	Role              string
	StartTime         time.Time
	EndTime           time.Time
	Status            string // "CONFIRMED" or "TENTATIVE"
}

// Write renders an iCal calendar containing the given events to w.
func Write(w io.Writer, instructorName string, events []BookingEvent) error {
	cal := ics.NewCalendar()
	cal.SetMethod(ics.MethodPublish)
	cal.SetProductId("-//Belay//Instructor Calendar//EN")
	cal.SetXWRCalName(fmt.Sprintf("Belay – %s", instructorName))
	cal.SetXWRTimezone("UTC")

	for _, e := range events {
		ev := cal.AddEvent(fmt.Sprintf("booking-%s-%s@belay", e.BookingID, e.EnquiryActivityID))
		ev.SetSummary(fmt.Sprintf("%s at %s", e.ActivityNames, e.SiteName))
		ev.SetDescription(fmt.Sprintf("Group: %s\nParticipants: %d\nRole: %s",
			e.GroupName, e.ParticipantCount, e.Role))
		ev.SetDtStampTime(time.Now().UTC())
		ev.SetStartAt(e.StartTime.UTC())
		ev.SetEndAt(e.EndTime.UTC())

		switch e.Status {
		case "CONFIRMED":
			ev.SetStatus(ics.ObjectStatusConfirmed)
		default:
			ev.SetStatus(ics.ObjectStatusTentative)
		}
	}

	return cal.SerializeTo(w)
}
