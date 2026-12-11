package workout

import (
	"math"
	"testing"
)

func intPtr(v int) *int           { return &v }
func floatPtr(v float64) *float64 { return &v }

func TestNewRoutineAssignsPositionsAndTrims(t *testing.T) {
	exercises := []*Exercise{
		{ID: "ex-1", RoutineID: "routine-1", Name: " Squat ", Sets: 3, Reps: intPtr(8), RestSeconds: 90},
		{ID: "ex-2", RoutineID: "routine-1", Name: "Plank", Sets: 2, DurationSeconds: intPtr(60), RestSeconds: 30},
	}
	routine, err := NewRoutine(" routine-1 ", "  Leg day  ", "  Heavy  ", exercises)
	if err != nil {
		t.Fatalf("NewRoutine: %v", err)
	}
	if routine.ID != "routine-1" || routine.Name != "Leg day" || routine.Notes != "Heavy" {
		t.Fatalf("unexpected routine fields: %+v", routine)
	}
	if exercises[0].Position != 0 || exercises[1].Position != 1 {
		t.Fatalf("positions = %d, %d; want 0, 1", exercises[0].Position, exercises[1].Position)
	}
	if exercises[0].Name != "Squat" {
		t.Fatalf("exercise name was not trimmed: %q", exercises[0].Name)
	}
}

func TestNewRoutineRejectsInvalidInput(t *testing.T) {
	valid := func() []*Exercise {
		return []*Exercise{{ID: "ex-1", RoutineID: "routine-1", Name: "Squat", Sets: 3, Reps: intPtr(8)}}
	}
	tests := []struct {
		name      string
		id        string
		routine   string
		exercises []*Exercise
	}{
		{"empty id", "", "Leg day", valid()},
		{"blank name", "routine-1", "   ", valid()},
		{"no exercises", "routine-1", "Leg day", nil},
		{"nil exercise", "routine-1", "Leg day", []*Exercise{nil}},
		{"blank exercise name", "routine-1", "Leg day", []*Exercise{{ID: "ex-1", RoutineID: "routine-1", Sets: 3, Reps: intPtr(8)}}},
		{"zero sets", "routine-1", "Leg day", []*Exercise{{ID: "ex-1", RoutineID: "routine-1", Name: "Squat", Sets: 0, Reps: intPtr(8)}}},
		{"no reps or duration", "routine-1", "Leg day", []*Exercise{{ID: "ex-1", RoutineID: "routine-1", Name: "Squat", Sets: 3}}},
		{"negative rest", "routine-1", "Leg day", []*Exercise{{ID: "ex-1", RoutineID: "routine-1", Name: "Squat", Sets: 3, Reps: intPtr(8), RestSeconds: -1}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewRoutine(tc.id, tc.routine, "", tc.exercises); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestExerciseValidateNumericBounds(t *testing.T) {
	validReps := &Exercise{ID: "ex-1", RoutineID: "routine-1", Name: "Squat", Sets: 3, Reps: intPtr(8)}
	if err := validReps.Validate(); err != nil {
		t.Fatalf("valid exercise rejected: %v", err)
	}

	tests := []struct {
		name string
		edit func(*Exercise)
	}{
		{"zero reps", func(e *Exercise) { e.Reps = intPtr(0) }},
		{"too many sets", func(e *Exercise) { e.Sets = maxSets + 1 }},
		{"negative weight", func(e *Exercise) { e.WeightKg = floatPtr(-0.1) }},
		{"NaN weight", func(e *Exercise) { e.WeightKg = floatPtr(math.NaN()) }},
		{"infinite weight", func(e *Exercise) { e.WeightKg = floatPtr(math.Inf(1)) }},
		{"too long rest", func(e *Exercise) { e.RestSeconds = maxRestSeconds + 1 }},
		{"too long duration", func(e *Exercise) { e.DurationSeconds = intPtr(maxDurationSeconds + 1) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exercise := *validReps
			tc.edit(&exercise)
			if err := exercise.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
