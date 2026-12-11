package workout

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"

	"github.com/diegobraga92/pudimproductivity/backend/internal/contexts/audit"
	"github.com/diegobraga92/pudimproductivity/backend/internal/platform/eventbus"
	"github.com/diegobraga92/pudimproductivity/backend/pkg/uuid"
)

// ExerciseInput is the shared shape for creating or replacing an exercise.
type ExerciseInput struct {
	ID              string
	Name            string
	Sets            int
	Reps            *int
	WeightKg        *float64
	DurationSeconds *int
	RestSeconds     int
}

// RoutineInput creates or fully replaces a routine and its ordered exercises.
type RoutineInput struct {
	Name      string
	Notes     string
	Exercises []ExerciseInput
}

// Repository persists routines and their exercises.
type Repository interface {
	ListRoutines(ctx context.Context) ([]*Routine, error)
	GetRoutine(ctx context.Context, id string) (*Routine, error)
	CreateRoutine(ctx context.Context, routine *Routine) error
	UpdateRoutine(ctx context.Context, routine *Routine) error
	DeleteRoutine(ctx context.Context, id string) error

	CreateExercise(ctx context.Context, routine *Routine, exercise *Exercise) error
	UpdateExercise(ctx context.Context, routineID string, exercise *Exercise) error
	DeleteExercise(ctx context.Context, routineID, exerciseID string) error
}

// Service coordinates persistence, audit logging and live event publication.
type Service interface {
	Create(ctx context.Context, in RoutineInput) (*Routine, error)
	List(ctx context.Context) ([]*Routine, error)
	Get(ctx context.Context, id string) (*Routine, error)
	Update(ctx context.Context, id string, in RoutineInput) (*Routine, error)
	Delete(ctx context.Context, id string) error

	CreateExercise(ctx context.Context, routineID string, in ExerciseInput) (*Exercise, error)
	UpdateExercise(ctx context.Context, routineID, exerciseID string, in ExerciseInput) (*Exercise, error)
	DeleteExercise(ctx context.Context, routineID, exerciseID string) error
}

type workoutService struct {
	repo  Repository
	audit audit.Logger
	bus   eventbus.Bus
}

// NewService builds the workout service; nil audit/bus dependencies are safe.
func NewService(repo Repository, auditLogger audit.Logger, bus eventbus.Bus) *workoutService {
	if auditLogger == nil {
		auditLogger = audit.NoopLogger{}
	}
	return &workoutService{repo: repo, audit: auditLogger, bus: bus}
}

func (s *workoutService) Create(ctx context.Context, in RoutineInput) (*Routine, error) {
	id := uuid.NewUUID()
	exercises := make([]*Exercise, 0, len(in.Exercises))
	for _, exercise := range in.Exercises {
		exerciseID := exercise.ID
		if exerciseID == "" {
			exerciseID = uuid.NewUUID()
		}
		created, err := NewExercise(exerciseID, id, exercise.Name, len(exercises), exercise.Sets,
			exercise.Reps, exercise.WeightKg, exercise.DurationSeconds, exercise.RestSeconds)
		if err != nil {
			return nil, fmt.Errorf("exercise %d: %w", len(exercises)+1, err)
		}
		exercises = append(exercises, created)
	}

	routine, err := NewRoutine(id, in.Name, in.Notes, exercises)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateRoutine(ctx, routine); err != nil {
		return nil, fmt.Errorf("persist workout routine: %w", err)
	}

	log.Info().Ctx(ctx).Str("routine_id", routine.ID).Int("exercises", len(routine.Exercises)).Msg("workout routine created")
	s.audit.Log(ctx, audit.ActionWorkoutRoutineCreated, audit.ResourceWorkoutRoutines, routine.ID, nil, map[string]any{
		"name":           routine.Name,
		"exercise_count": len(routine.Exercises),
		"exercise_names": exerciseNames(routine.Exercises),
	})
	s.publish(ctx, eventbus.EventWorkoutRoutineCreated, toRoutineResponse(routine))
	return routine, nil
}

func (s *workoutService) List(ctx context.Context) ([]*Routine, error) {
	return s.repo.ListRoutines(ctx)
}

func (s *workoutService) Get(ctx context.Context, id string) (*Routine, error) {
	return s.repo.GetRoutine(ctx, id)
}

func (s *workoutService) Update(ctx context.Context, id string, in RoutineInput) (*Routine, error) {
	exercises := make([]*Exercise, 0, len(in.Exercises))
	for _, exercise := range in.Exercises {
		exerciseID := exercise.ID
		if exerciseID == "" {
			exerciseID = uuid.NewUUID()
		}
		updated, err := NewExercise(exerciseID, id, exercise.Name, len(exercises), exercise.Sets,
			exercise.Reps, exercise.WeightKg, exercise.DurationSeconds, exercise.RestSeconds)
		if err != nil {
			return nil, fmt.Errorf("exercise %d: %w", len(exercises)+1, err)
		}
		exercises = append(exercises, updated)
	}

	routine, err := NewRoutine(id, in.Name, in.Notes, exercises)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateRoutine(ctx, routine); err != nil {
		return nil, err // ErrNotFound passes through
	}

	log.Info().Ctx(ctx).Str("routine_id", routine.ID).Int("exercises", len(routine.Exercises)).Msg("workout routine updated")
	s.audit.Log(ctx, audit.ActionWorkoutRoutineUpdated, audit.ResourceWorkoutRoutines, routine.ID, nil, map[string]any{
		"name":           routine.Name,
		"exercise_count": len(routine.Exercises),
	})
	s.publish(ctx, eventbus.EventWorkoutRoutineUpdated, toRoutineResponse(routine))
	return routine, nil
}

func (s *workoutService) Delete(ctx context.Context, id string) error {
	if err := s.repo.DeleteRoutine(ctx, id); err != nil {
		return err // ErrNotFound passes through
	}
	s.audit.Log(ctx, audit.ActionWorkoutRoutineDeleted, audit.ResourceWorkoutRoutines, id, nil, nil)
	s.publish(ctx, eventbus.EventWorkoutRoutineDeleted, map[string]any{"id": id})
	return nil
}

func (s *workoutService) CreateExercise(ctx context.Context, routineID string, in ExerciseInput) (*Exercise, error) {
	routine, err := s.repo.GetRoutine(ctx, routineID)
	if err != nil {
		return nil, err
	}
	id := in.ID
	if id == "" {
		id = uuid.NewUUID()
	}
	exercise, err := NewExercise(id, routineID, in.Name, len(routine.Exercises), in.Sets,
		in.Reps, in.WeightKg, in.DurationSeconds, in.RestSeconds)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateExercise(ctx, routine, exercise); err != nil {
		return nil, fmt.Errorf("persist workout exercise: %w", err)
	}

	s.audit.Log(ctx, audit.ActionWorkoutRoutineUpdated, audit.ResourceWorkoutRoutines, routineID, nil, map[string]any{
		"exercise_id": exercise.ID,
		"name":        exercise.Name,
	})
	s.publishRoutineUpdated(ctx, routineID)
	return exercise, nil
}

func (s *workoutService) UpdateExercise(ctx context.Context, routineID, exerciseID string, in ExerciseInput) (*Exercise, error) {
	exercise, err := NewExercise(exerciseID, routineID, in.Name, 0, in.Sets,
		in.Reps, in.WeightKg, in.DurationSeconds, in.RestSeconds)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateExercise(ctx, routineID, exercise); err != nil {
		return nil, err // ErrNotFound passes through
	}

	s.audit.Log(ctx, audit.ActionWorkoutRoutineUpdated, audit.ResourceWorkoutRoutines, routineID, nil, map[string]any{
		"exercise_id": exercise.ID,
		"name":        exercise.Name,
	})
	s.publishRoutineUpdated(ctx, routineID)
	return exercise, nil
}

func (s *workoutService) DeleteExercise(ctx context.Context, routineID, exerciseID string) error {
	if err := s.repo.DeleteExercise(ctx, routineID, exerciseID); err != nil {
		return err // ErrNotFound passes through
	}
	s.audit.Log(ctx, audit.ActionWorkoutRoutineUpdated, audit.ResourceWorkoutRoutines, routineID, nil, map[string]any{
		"exercise_id": exerciseID,
		"deleted":     true,
	})
	s.publishRoutineUpdated(ctx, routineID)
	return nil
}

// publishRoutineUpdated reloads the aggregate so clients receive the complete
// exercise list after a nested exercise mutation.
func (s *workoutService) publishRoutineUpdated(ctx context.Context, routineID string) {
	routine, err := s.repo.GetRoutine(ctx, routineID)
	if err != nil {
		log.Warn().Err(err).Str("routine_id", routineID).Msg("failed to load workout routine for event")
		return
	}
	s.publish(ctx, eventbus.EventWorkoutRoutineUpdated, toRoutineResponse(routine))
}

func (s *workoutService) publish(ctx context.Context, typ eventbus.EventType, payload interface{}) {
	if s.bus == nil {
		return
	}
	if err := s.bus.Publish(ctx, typ, payload); err != nil {
		log.Warn().Err(err).Str("event_type", string(typ)).Msg("failed to publish workout event")
	}
}

func exerciseNames(exercises []*Exercise) []string {
	out := make([]string, len(exercises))
	for i, exercise := range exercises {
		out[i] = exercise.Name
	}
	return out
}
