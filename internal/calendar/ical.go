package calendar

import (
	"fmt"
	"io"
	"time"

	ics "github.com/arran4/golang-ical"
)

// BookingEvent represents one activity slot in an instructor's iCal feed.
type BookingEvent struct {
	UID              string // unique iCal identifier, e.g. "booking-<id>-<slot>@belay"
	ActivityNames    string
	SiteName         string
	GroupName        string
	ParticipantCount int
	Role             string
	StartTime        time.Time
	EndTime          time.Time
	Status           string // "CONFIRMED" or "TENTATIVE"
}

// PublicSlot is a single confirmed activity slot for the public iCal feed.
type PublicSlot struct {
	UID          string
	ActivityName string
	SiteName     string
	StartTime    time.Time
	EndTime      time.Time
}

// WritePublic renders a public iCal calendar showing activity + site + time only.
func WritePublic(w io.Writer, calName string, slots []PublicSlot) error {
	cal := ics.NewCalendar()
	cal.SetMethod(ics.MethodPublish)
	cal.SetProductId("-//Belay//Public Calendar//EN")
	cal.SetXWRCalName(calName)
	cal.SetXWRTimezone("UTC")

	for _, s := range slots {
		ev := cal.AddEvent(s.UID)
		summary := s.ActivityName
		if s.SiteName != "" {
			summary = fmt.Sprintf("%s at %s", s.ActivityName, s.SiteName)
		}
		ev.SetSummary(summary)
		ev.SetDtStampTime(time.Now().UTC())
		ev.SetStartAt(s.StartTime.UTC())
		ev.SetEndAt(s.EndTime.UTC())
		ev.SetStatus(ics.ObjectStatusConfirmed)
	}

	return cal.SerializeTo(w)
}

// Write renders an iCal calendar containing the given events to w.
func Write(w io.Writer, instructorName string, events []BookingEvent) error {
	cal := ics.NewCalendar()
	cal.SetMethod(ics.MethodPublish)
	cal.SetProductId("-//Belay//Instructor Calendar//EN")
	cal.SetXWRCalName(fmt.Sprintf("Belay – %s", instructorName))
	cal.SetXWRTimezone("UTC")

	for _, e := range events {
		ev := cal.AddEvent(e.UID)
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
