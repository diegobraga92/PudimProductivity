// Package workout owns reusable workout routines and their ordered exercises.
package workout

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNotFound is returned when a routine or exercise does not exist.
var ErrNotFound = errors.New("workout not found")

const (
	maxNameLength        = 120
	maxNotesLength       = 2000
	maxSets              = 100
	maxReps              = 10000
	maxWeightKg          = 10000
	maxDurationSeconds   = 24 * 60 * 60
	maxRestSeconds       = 60 * 60
	exerciseNameMaxRunes = 120
)

// Exercise is one ordered movement inside a routine.
type Exercise struct {
	ID              string
	RoutineID       string
	Name            string
	Position        int
	Sets            int
	Reps            *int
	WeightKg        *float64
	DurationSeconds *int
	RestSeconds     int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Routine is a reusable workout with exercises in display order.
type Routine struct {
	ID        string
	Name      string
	Notes     string
	Exercises []*Exercise
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewRoutine validates a routine and assigns exercise positions from slice order.
func NewRoutine(id, name, notes string, exercises []*Exercise) (*Routine, error) {
	routine := &Routine{
		ID:        strings.TrimSpace(id),
		Name:      strings.TrimSpace(name),
		Notes:     strings.TrimSpace(notes),
		Exercises: exercises,
	}
	if routine.ID == "" {
		return nil, errors.New("routine id is required")
	}
	if err := validateName("routine name", routine.Name, maxNameLength); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(routine.Notes) > maxNotesLength {
		return nil, fmt.Errorf("routine notes must be at most %d characters", maxNotesLength)
	}
	if len(exercises) == 0 {
		return nil, errors.New("a routine needs at least one exercise")
	}
	for i, exercise := range exercises {
		if exercise == nil {
			return nil, fmt.Errorf("exercise %d is missing", i+1)
		}
		exercise.ID = strings.TrimSpace(exercise.ID)
		exercise.RoutineID = strings.TrimSpace(exercise.RoutineID)
		exercise.Name = strings.TrimSpace(exercise.Name)
		exercise.Position = i
		if err := exercise.Validate(); err != nil {
			return nil, fmt.Errorf("exercise %d: %w", i+1, err)
		}
	}
	return routine, nil
}

// NewExercise validates a single exercise.
func NewExercise(id, routineID, name string, position, sets int, reps *int, weightKg *float64, durationSeconds *int, restSeconds int) (*Exercise, error) {
	exercise := &Exercise{
		ID:              strings.TrimSpace(id),
		RoutineID:       strings.TrimSpace(routineID),
		Name:            strings.TrimSpace(name),
		Position:        position,
		Sets:            sets,
		Reps:            reps,
		WeightKg:        weightKg,
		DurationSeconds: durationSeconds,
		RestSeconds:     restSeconds,
	}
	if err := exercise.Validate(); err != nil {
		return nil, err
	}
	return exercise, nil
}

// Validate checks the exercise invariants shared by create and update paths.
func (e *Exercise) Validate() error {
	if strings.TrimSpace(e.ID) == "" {
		return errors.New("exercise id is required")
	}
	if strings.TrimSpace(e.RoutineID) == "" {
		return errors.New("routine id is required")
	}
	if err := validateName("exercise name", e.Name, exerciseNameMaxRunes); err != nil {
		return err
	}
	if e.Position < 0 {
		return errors.New("exercise position cannot be negative")
	}
	if e.Sets < 1 || e.Sets > maxSets {
		return fmt.Errorf("sets must be between 1 and %d", maxSets)
	}
	if e.Reps == nil && e.DurationSeconds == nil {
		return errors.New("an exercise needs reps or a duration")
	}
	if e.Reps != nil && (*e.Reps < 1 || *e.Reps > maxReps) {
		return fmt.Errorf("reps must be between 1 and %d", maxReps)
	}
	if e.WeightKg != nil {
		if math.IsNaN(*e.WeightKg) || math.IsInf(*e.WeightKg, 0) || *e.WeightKg < 0 || *e.WeightKg > maxWeightKg {
			return fmt.Errorf("weight must be between 0 and %d kg", maxWeightKg)
		}
	}
	if e.DurationSeconds != nil && (*e.DurationSeconds < 1 || *e.DurationSeconds > maxDurationSeconds) {
		return fmt.Errorf("duration must be between 1 and %d seconds", maxDurationSeconds)
	}
	if e.RestSeconds < 0 || e.RestSeconds > maxRestSeconds {
		return fmt.Errorf("rest must be between 0 and %d seconds", maxRestSeconds)
	}
	return nil
}

func validateName(label, value string, max int) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", label)
	}
	if utf8.RuneCountInString(value) > max {
		return fmt.Errorf("%s must be at most %d characters", label, max)
	}
	return nil
}
