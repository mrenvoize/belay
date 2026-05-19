package staffing_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/martinrenvoize/belay/internal/staffing"
)

var (
	actClimbing  = uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000001")
	actAbseiling = uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000002")
	actZipLine   = uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000003")

	instrAlice = uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000001")
	instrBob   = uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000002")
	instrCarol = uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000003")

	slot1ID = uuid.MustParse("cccccccc-0000-0000-0000-000000000001")
	slot2ID = uuid.MustParse("cccccccc-0000-0000-0000-000000000002")
	slot3ID = uuid.MustParse("cccccccc-0000-0000-0000-000000000003")

	t9  = time.Date(2025, 6, 1, 9, 0, 0, 0, time.UTC)
	t10 = time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC)
	t11 = time.Date(2025, 6, 1, 11, 0, 0, 0, time.UTC)
	t12 = time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	t13 = time.Date(2025, 6, 1, 13, 0, 0, 0, time.UTC)

	slotClimbing = staffing.ActivitySlot{ID: slot1ID, ActivityID: actClimbing, StartTime: t9, EndTime: t11}
	slotAbseil   = staffing.ActivitySlot{ID: slot2ID, ActivityID: actAbseiling, StartTime: t9, EndTime: t11}
	slotZip      = staffing.ActivitySlot{ID: slot3ID, ActivityID: actZipLine, StartTime: t11, EndTime: t13}
)

func TestIsSlotCovered(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name             string
		slot             staffing.ActivitySlot
		allSlots         []staffing.ActivitySlot
		assignments      []staffing.Assignment
		qualifications   []staffing.Qualification
		dualSupervisions []staffing.DualSupervision
		want             bool
	}{
		{
			name:     "direct coverage: basic-qualified lead",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleLead},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelBasic},
			},
			want: true,
		},
		{
			name:     "direct coverage: supervising-qualified lead",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleLead},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
			},
			want: true,
		},
		{
			name:     "training-only coverage: should fail — training cannot lead",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing},
			assignments: []staffing.Assignment{
				{InstructorID: instrBob, SlotID: slot1ID, Role: staffing.RoleLead},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrBob, ActivityID: actClimbing, Level: staffing.LevelTraining},
			},
			want: false,
		},
		{
			name:     "no assignments: not covered",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing},
			want:     false,
		},
		{
			name:     "assistant only without lead: not covered",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleAssistant},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelBasic},
			},
			want: false,
		},
		{
			name:     "dual supervision: supervising instructor + assistant covers slot",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing, slotAbseil},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleDualSupervisor},
				{InstructorID: instrBob, SlotID: slot1ID, Role: staffing.RoleAssistant},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelSupervising},
				{InstructorID: instrBob, ActivityID: actClimbing, Level: staffing.LevelTraining},
			},
			dualSupervisions: []staffing.DualSupervision{
				{InstructorID: instrAlice, SlotID1: slot1ID, SlotID2: slot2ID},
			},
			want: true,
		},
		{
			name:     "dual supervision: missing assistant means not covered",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing, slotAbseil},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleDualSupervisor},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelSupervising},
			},
			dualSupervisions: []staffing.DualSupervision{
				{InstructorID: instrAlice, SlotID1: slot1ID, SlotID2: slot2ID},
			},
			want: false,
		},
		{
			name:     "dual supervision: basic-qualified instructor cannot dual-supervise",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing, slotAbseil},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleDualSupervisor},
				{InstructorID: instrBob, SlotID: slot1ID, Role: staffing.RoleAssistant},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelBasic},
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelSupervising},
			},
			dualSupervisions: []staffing.DualSupervision{
				{InstructorID: instrAlice, SlotID1: slot1ID, SlotID2: slot2ID},
			},
			want: false,
		},
		{
			name:     "mixed qualification levels: supervising lead covers basic assistant",
			slot:     slotClimbing,
			allSlots: []staffing.ActivitySlot{slotClimbing},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleLead},
				{InstructorID: instrBob, SlotID: slot1ID, Role: staffing.RoleAssistant},
				{InstructorID: instrCarol, SlotID: slot1ID, Role: staffing.RoleAssistant},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
				{InstructorID: instrBob, ActivityID: actClimbing, Level: staffing.LevelBasic},
				{InstructorID: instrCarol, ActivityID: actClimbing, Level: staffing.LevelTraining},
			},
			want: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := staffing.IsSlotCovered(tc.slot, tc.allSlots, tc.assignments, tc.qualifications, tc.dualSupervisions)
			if got != tc.want {
				t.Errorf("IsSlotCovered() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsEnquiryCovered(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name             string
		slots            []staffing.ActivitySlot
		assignments      []staffing.Assignment
		qualifications   []staffing.Qualification
		dualSupervisions []staffing.DualSupervision
		want             bool
	}{
		{
			name:  "all slots covered",
			slots: []staffing.ActivitySlot{slotClimbing, slotZip},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleLead},
				{InstructorID: instrBob, SlotID: slot3ID, Role: staffing.RoleLead},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelBasic},
				{InstructorID: instrBob, ActivityID: actZipLine, Level: staffing.LevelBasic},
			},
			want: true,
		},
		{
			name:  "one slot uncovered means enquiry not staffable",
			slots: []staffing.ActivitySlot{slotClimbing, slotZip},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleLead},
				// slot3 (zip line) has no assignment
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelBasic},
			},
			want: false,
		},
		{
			name:  "overlapping slots: both covered via dual supervision",
			slots: []staffing.ActivitySlot{slotClimbing, slotAbseil},
			assignments: []staffing.Assignment{
				{InstructorID: instrAlice, SlotID: slot1ID, Role: staffing.RoleDualSupervisor},
				{InstructorID: instrAlice, SlotID: slot2ID, Role: staffing.RoleDualSupervisor},
				{InstructorID: instrBob, SlotID: slot1ID, Role: staffing.RoleAssistant},
				{InstructorID: instrCarol, SlotID: slot2ID, Role: staffing.RoleAssistant},
			},
			qualifications: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelSupervising},
				{InstructorID: instrBob, ActivityID: actClimbing, Level: staffing.LevelTraining},
				{InstructorID: instrCarol, ActivityID: actAbseiling, Level: staffing.LevelTraining},
			},
			dualSupervisions: []staffing.DualSupervision{
				{InstructorID: instrAlice, SlotID1: slot1ID, SlotID2: slot2ID},
			},
			want: true,
		},
		{
			name:  "empty enquiry is trivially covered",
			slots: []staffing.ActivitySlot{},
			want:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := staffing.IsEnquiryCovered(tc.slots, tc.assignments, tc.qualifications, tc.dualSupervisions)
			if got != tc.want {
				t.Errorf("IsEnquiryCovered() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOverlappingSlots(t *testing.T) {
	t.Parallel()

	slots := []staffing.ActivitySlot{slotClimbing, slotAbseil, slotZip}
	// slotClimbing: 09:00–11:00, slotAbseil: 09:00–11:00 (overlap), slotZip: 11:00–13:00 (no overlap)
	pairs := staffing.OverlappingSlots(slots)
	if len(pairs) != 1 {
		t.Errorf("expected 1 overlapping pair, got %d", len(pairs))
	}
}

func TestInstructorCanDualSupervise(t *testing.T) {
	t.Parallel()

	quals := []staffing.Qualification{
		{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
		{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelSupervising},
		{InstructorID: instrBob, ActivityID: actClimbing, Level: staffing.LevelBasic},
		{InstructorID: instrBob, ActivityID: actAbseiling, Level: staffing.LevelSupervising},
	}

	if !staffing.InstructorCanDualSupervise(instrAlice, slotClimbing, slotAbseil, quals) {
		t.Error("Alice should be able to dual-supervise climbing+abseiling")
	}
	if staffing.InstructorCanDualSupervise(instrBob, slotClimbing, slotAbseil, quals) {
		t.Error("Bob should not be able to dual-supervise (only basic for climbing)")
	}
}

func TestCanCoverActivity(t *testing.T) {
	t.Parallel()

	// Abseil rules: 2 stations; supervising can supervise 1 trainee; basic covers 1 only; training needs supervision.
	abseilRules := staffing.ActivityRules{
		StationsCount: 2,
		QualRules: map[staffing.QualLevel]staffing.QualRule{
			staffing.LevelSupervising: {DirectStations: 1, MaxSupervisedTrainees: 1},
			staffing.LevelBasic:      {DirectStations: 1, MaxSupervisedTrainees: 0},
			staffing.LevelTraining:   {DirectStations: 0, MaxSupervisedTrainees: 0},
		},
	}

	// Climbing rules: 3 stations; supervising can supervise 2 trainees.
	climbingRules := staffing.ActivityRules{
		StationsCount: 3,
		QualRules: map[staffing.QualLevel]staffing.QualRule{
			staffing.LevelSupervising: {DirectStations: 1, MaxSupervisedTrainees: 2},
			staffing.LevelBasic:      {DirectStations: 1, MaxSupervisedTrainees: 0},
			staffing.LevelTraining:   {DirectStations: 0, MaxSupervisedTrainees: 0},
		},
	}

	tests := []struct {
		name           string
		activityID     uuid.UUID
		availableQuals []staffing.Qualification
		rules          staffing.ActivityRules
		want           bool
	}{
		{
			name:       "abseil: two basic instructors cover both ropes",
			activityID: actAbseiling,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelBasic},
				{InstructorID: instrBob, ActivityID: actAbseiling, Level: staffing.LevelBasic},
			},
			rules: abseilRules,
			want:  true,
		},
		{
			name:       "abseil: supervising + training covers both ropes",
			activityID: actAbseiling,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelSupervising},
				{InstructorID: instrBob, ActivityID: actAbseiling, Level: staffing.LevelTraining},
			},
			rules: abseilRules,
			want:  true,
		},
		{
			name:       "abseil: single basic only covers one rope",
			activityID: actAbseiling,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelBasic},
			},
			rules: abseilRules,
			want:  false,
		},
		{
			name:       "abseil: training only, no supervisor — cannot run",
			activityID: actAbseiling,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actAbseiling, Level: staffing.LevelTraining},
				{InstructorID: instrBob, ActivityID: actAbseiling, Level: staffing.LevelTraining},
			},
			rules: abseilRules,
			want:  false,
		},
		{
			name:       "climbing: supervising + 2 trainees covers all 3 ropes",
			activityID: actClimbing,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
				{InstructorID: instrBob, ActivityID: actClimbing, Level: staffing.LevelTraining},
				{InstructorID: instrCarol, ActivityID: actClimbing, Level: staffing.LevelTraining},
			},
			rules: climbingRules,
			want:  true,
		},
		{
			name:       "climbing: supervising can only enable 2 trainees even if 3 are available",
			activityID: actClimbing,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelSupervising},
				{InstructorID: instrBob, ActivityID: actClimbing, Level: staffing.LevelTraining},
				{InstructorID: instrCarol, ActivityID: actClimbing, Level: staffing.LevelTraining},
				{InstructorID: uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000004"), ActivityID: actClimbing, Level: staffing.LevelTraining},
			},
			rules: climbingRules,
			want:  true, // 1 + 2 enabled = 3 stations
		},
		{
			name:       "climbing: single basic only covers 1 of 3 ropes",
			activityID: actClimbing,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actClimbing, Level: staffing.LevelBasic},
			},
			rules: climbingRules,
			want:  false,
		},
		{
			name:       "default rules: single supervising covers 1-station activity",
			activityID: actZipLine,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actZipLine, Level: staffing.LevelSupervising},
			},
			rules: staffing.ActivityRules{}, // all defaults
			want:  true,
		},
		{
			name:       "default rules: training alone cannot cover anything",
			activityID: actZipLine,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actZipLine, Level: staffing.LevelTraining},
			},
			rules: staffing.ActivityRules{},
			want:  false,
		},
		{
			name:       "default rules: supervising + training covers 1-station activity",
			activityID: actZipLine,
			availableQuals: []staffing.Qualification{
				{InstructorID: instrAlice, ActivityID: actZipLine, Level: staffing.LevelSupervising},
				{InstructorID: instrBob, ActivityID: actZipLine, Level: staffing.LevelTraining},
			},
			rules: staffing.ActivityRules{},
			want:  true,
		},
		{
			name:           "no instructors available",
			activityID:     actAbseiling,
			availableQuals: []staffing.Qualification{},
			rules:          abseilRules,
			want:           false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := staffing.CanCoverActivity(tc.activityID, tc.availableQuals, tc.rules)
			if got != tc.want {
				t.Errorf("CanCoverActivity() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNonOverlappingSlotsDontTriggerDualSupervisionCheck(t *testing.T) {
	t.Parallel()

	// slotClimbing (9-11) and slotZip (11-13) don't overlap
	slots := []staffing.ActivitySlot{slotClimbing, slotZip}
	pairs := staffing.OverlappingSlots(slots)
	if len(pairs) != 0 {
		t.Errorf("expected 0 overlapping pairs for non-overlapping slots, got %d", len(pairs))
	}
}

func TestSlotBoundaryExactlyTouching(t *testing.T) {
	t.Parallel()

	// Slots touching at boundary (end == start) should NOT be considered overlapping
	a := staffing.ActivitySlot{ID: slot1ID, ActivityID: actClimbing, StartTime: t9, EndTime: t10}
	b := staffing.ActivitySlot{ID: slot2ID, ActivityID: actAbseiling, StartTime: t10, EndTime: t11}

	pairs := staffing.OverlappingSlots([]staffing.ActivitySlot{a, b})
	if len(pairs) != 0 {
		t.Errorf("boundary-touching slots should not overlap, got %d pairs", len(pairs))
	}
}
