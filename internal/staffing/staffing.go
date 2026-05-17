// Package staffing implements the staffability calculation for enquiries.
// It has no HTTP or database dependencies — all inputs are plain Go values.
package staffing

import (
	"time"

	"github.com/google/uuid"
)

type QualLevel string

const (
	LevelSupervising QualLevel = "supervising"
	LevelBasic       QualLevel = "basic"
	LevelTraining    QualLevel = "training"
)

type Role string

const (
	RoleLead           Role = "lead"
	RoleAssistant      Role = "assistant"
	RoleDualSupervisor Role = "dual_supervisor"
)

// ActivitySlot represents a single enquiry_activity record.
type ActivitySlot struct {
	ID         uuid.UUID
	ActivityID uuid.UUID
	StartTime  time.Time
	EndTime    time.Time
}

// Qualification represents an instructor's qualification for an activity.
type Qualification struct {
	InstructorID uuid.UUID
	ActivityID   uuid.UUID
	Level        QualLevel
}

// Assignment represents an instructor assigned to an activity slot within a booking.
type Assignment struct {
	InstructorID  uuid.UUID
	SlotID        uuid.UUID // enquiry_activity ID
	Role          Role
}

// DualSupervision records that one instructor supervises two overlapping slots.
type DualSupervision struct {
	InstructorID uuid.UUID
	SlotID1      uuid.UUID
	SlotID2      uuid.UUID
}

// IsSlotCovered returns true if the activity slot has sufficient instructor coverage.
//
// Option A (direct): at least one assignment with role=lead whose instructor holds
// basic or supervising qualification for the slot's activity.
//
// Option B (dual supervision): one instructor with role=dual_supervisor who holds
// supervising qualification for this activity AND the paired activity, with a
// DualSupervision record, plus at least one additional role=assistant.
func IsSlotCovered(
	slot ActivitySlot,
	allSlots []ActivitySlot,
	assignments []Assignment,
	qualifications []Qualification,
	dualSupervisions []DualSupervision,
) bool {
	qualMap := buildQualMap(qualifications)

	slotAssignments := filterBySlot(assignments, slot.ID)

	// Option A — direct coverage
	for _, a := range slotAssignments {
		if a.Role == RoleLead {
			level := qualMap[qualKey(a.InstructorID, slot.ActivityID)]
			if level == LevelBasic || level == LevelSupervising {
				return true
			}
		}
	}

	// Option B — dual supervision coverage
	slotByID := buildSlotMap(allSlots)
	for _, ds := range dualSupervisions {
		if ds.SlotID1 != slot.ID && ds.SlotID2 != slot.ID {
			continue
		}
		pairedSlotID := ds.SlotID2
		if ds.SlotID2 == slot.ID {
			pairedSlotID = ds.SlotID1
		}
		pairedSlot, ok := slotByID[pairedSlotID]
		if !ok {
			continue
		}

		// Instructor must hold supervising for both activities
		if qualMap[qualKey(ds.InstructorID, slot.ActivityID)] != LevelSupervising {
			continue
		}
		if qualMap[qualKey(ds.InstructorID, pairedSlot.ActivityID)] != LevelSupervising {
			continue
		}

		// Must have a dual_supervisor assignment on this slot
		hasDualSupervisorAssignment := false
		for _, a := range slotAssignments {
			if a.InstructorID == ds.InstructorID && a.Role == RoleDualSupervisor {
				hasDualSupervisorAssignment = true
				break
			}
		}
		if !hasDualSupervisorAssignment {
			continue
		}

		// Must have at least one additional assistant
		assistantCount := 0
		for _, a := range slotAssignments {
			if a.InstructorID != ds.InstructorID && a.Role == RoleAssistant {
				assistantCount++
			}
		}
		if assistantCount >= 1 {
			return true
		}
	}

	return false
}

// IsEnquiryCovered returns true when every activity slot is covered.
func IsEnquiryCovered(
	slots []ActivitySlot,
	assignments []Assignment,
	qualifications []Qualification,
	dualSupervisions []DualSupervision,
) bool {
	for _, slot := range slots {
		if !IsSlotCovered(slot, slots, assignments, qualifications, dualSupervisions) {
			return false
		}
	}
	return true
}

// OverlappingSlots returns all pairs of slots whose time windows overlap.
func OverlappingSlots(slots []ActivitySlot) [][2]ActivitySlot {
	var pairs [][2]ActivitySlot
	for i := 0; i < len(slots); i++ {
		for j := i + 1; j < len(slots); j++ {
			if overlaps(slots[i], slots[j]) {
				pairs = append(pairs, [2]ActivitySlot{slots[i], slots[j]})
			}
		}
	}
	return pairs
}

// InstructorCanDualSupervise returns true when the instructor holds supervising
// qualification for both activities in the pair.
func InstructorCanDualSupervise(instructorID uuid.UUID, slot1, slot2 ActivitySlot, qualifications []Qualification) bool {
	qm := buildQualMap(qualifications)
	return qm[qualKey(instructorID, slot1.ActivityID)] == LevelSupervising &&
		qm[qualKey(instructorID, slot2.ActivityID)] == LevelSupervising
}

// --- helpers ---

type qualKeyType struct {
	instructorID uuid.UUID
	activityID   uuid.UUID
}

func qualKey(instructorID, activityID uuid.UUID) qualKeyType {
	return qualKeyType{instructorID, activityID}
}

func buildQualMap(qualifications []Qualification) map[qualKeyType]QualLevel {
	m := make(map[qualKeyType]QualLevel, len(qualifications))
	for _, q := range qualifications {
		m[qualKey(q.InstructorID, q.ActivityID)] = q.Level
	}
	return m
}

func buildSlotMap(slots []ActivitySlot) map[uuid.UUID]ActivitySlot {
	m := make(map[uuid.UUID]ActivitySlot, len(slots))
	for _, s := range slots {
		m[s.ID] = s
	}
	return m
}

func filterBySlot(assignments []Assignment, slotID uuid.UUID) []Assignment {
	var out []Assignment
	for _, a := range assignments {
		if a.SlotID == slotID {
			out = append(out, a)
		}
	}
	return out
}

func overlaps(a, b ActivitySlot) bool {
	return a.StartTime.Before(b.EndTime) && b.StartTime.Before(a.EndTime)
}
