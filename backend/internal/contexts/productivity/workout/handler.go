package workout

import (
	"time"
)

// ExerciseRequest is the JSON body for routine-level and nested exercise writes.
type ExerciseRequest struct {
	ID              string   `json:"id,omitempty"`
	Name            string   `json:"name"`
	Sets            int      `json:"sets"`
	Reps            *int     `json:"reps"`
	WeightKg        *float64 `json:"weight_kg"`
	DurationSeconds *int     `json:"duration_seconds"`
	RestSeconds     *int     `json:"rest_seconds"`
}

func (in ExerciseRequest) toInput() ExerciseInput {
	rest := 60
	if in.RestSeconds != nil {
		rest = *in.RestSeconds
	}
	return ExerciseInput{
		ID:              in.ID,
		Name:            in.Name,
		Sets:            in.Sets,
		Reps:            in.Reps,
		WeightKg:        in.WeightKg,
		DurationSeconds: in.DurationSeconds,
		RestSeconds:     rest,
	}
}

// RoutineRequest creates or fully replaces a routine.
type RoutineRequest struct {
	Name      string            `json:"name"`
	Notes     string            `json:"notes"`
	Exercises []ExerciseRequest `json:"exercises"`
}

func (in RoutineRequest) toInput() RoutineInput {
	exercises := make([]ExerciseInput, 0, len(in.Exercises))
	for _, exercise := range in.Exercises {
		exercises = append(exercises, exercise.toInput())
	}
	return RoutineInput{Name: in.Name, Notes: in.Notes, Exercises: exercises}
}

// ExerciseResponse is one exercise inside a routine response.
type ExerciseResponse struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Position        int      `json:"position"`
	Sets            int      `json:"sets"`
	Reps            *int     `json:"reps"`
	WeightKg        *float64 `json:"weight_kg"`
	DurationSeconds *int     `json:"duration_seconds"`
	RestSeconds     int      `json:"rest_seconds"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
}

// RoutineResponse is the aggregate shape used by REST and live events.
type RoutineResponse struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Notes     string             `json:"notes"`
	Exercises []ExerciseResponse `json:"exercises"`
	CreatedAt string             `json:"created_at"`
	UpdatedAt string             `json:"updated_at"`
}

func toExerciseResponse(exercise *Exercise) ExerciseResponse {
	return ExerciseResponse{
		ID:              exercise.ID,
		Name:            exercise.Name,
		Position:        exercise.Position,
		Sets:            exercise.Sets,
		Reps:            exercise.Reps,
		WeightKg:        exercise.WeightKg,
		DurationSeconds: exercise.DurationSeconds,
		RestSeconds:     exercise.RestSeconds,
		CreatedAt:       exercise.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       exercise.UpdatedAt.Format(time.RFC3339),
	}
}

func toRoutineResponse(routine *Routine) RoutineResponse {
	exercises := make([]ExerciseResponse, 0, len(routine.Exercises))
	for _, exercise := range routine.Exercises {
		exercises = append(exercises, toExerciseResponse(exercise))
	}
	return RoutineResponse{
		ID:        routine.ID,
		Name:      routine.Name,
		Notes:     routine.Notes,
		Exercises: exercises,
		CreatedAt: routine.CreatedAt.Format(time.RFC3339),
		UpdatedAt: routine.UpdatedAt.Format(time.RFC3339),
	}
}

func toRoutineResponses(routines []*Routine) []RoutineResponse {
	out := make([]RoutineResponse, 0, len(routines))
	for _, routine := range routines {
		out = append(out, toRoutineResponse(routine))
	}
	return out
}
