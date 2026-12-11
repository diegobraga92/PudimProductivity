package workout

import (
	"context"
	"testing"

	"github.com/diegobraga92/pudimproductivity/backend/internal/contexts/audit"
	"github.com/diegobraga92/pudimproductivity/backend/internal/platform/eventbus"
)

type fakeWorkoutRepo struct {
	routines       []*Routine
	getRoutine     *Routine
	getErr         error
	createdRoutine *Routine
	updatedRoutine *Routine
	deletedRoutine string
	createErr      error
	updateErr      error
	deleteErr      error

	createdExercise *Exercise
	updatedExercise *Exercise
	deletedExercise [2]string
}

func (f *fakeWorkoutRepo) ListRoutines(context.Context) ([]*Routine, error) { return f.routines, nil }

func (f *fakeWorkoutRepo) GetRoutine(context.Context, string) (*Routine, error) {
	return f.getRoutine, f.getErr
}

func (f *fakeWorkoutRepo) CreateRoutine(_ context.Context, routine *Routine) error {
	f.createdRoutine = routine
	return f.createErr
}

func (f *fakeWorkoutRepo) UpdateRoutine(_ context.Context, routine *Routine) error {
	f.updatedRoutine = routine
	return f.updateErr
}

func (f *fakeWorkoutRepo) DeleteRoutine(_ context.Context, id string) error {
	f.deletedRoutine = id
	return f.deleteErr
}

func (f *fakeWorkoutRepo) CreateExercise(_ context.Context, _ *Routine, exercise *Exercise) error {
	f.createdExercise = exercise
	if f.getRoutine != nil {
		f.getRoutine.Exercises = append(f.getRoutine.Exercises, exercise)
	}
	return nil
}

func (f *fakeWorkoutRepo) UpdateExercise(_ context.Context, _ string, exercise *Exercise) error {
	f.updatedExercise = exercise
	return f.updateErr
}

func (f *fakeWorkoutRepo) DeleteExercise(_ context.Context, routineID, exerciseID string) error {
	f.deletedExercise = [2]string{routineID, exerciseID}
	return f.deleteErr
}

type workoutAuditSpy struct {
	actions []string
}

func (s *workoutAuditSpy) Log(_ context.Context, action, _, _ string, _, _ any) {
	s.actions = append(s.actions, action)
}

type workoutBusSpy struct {
	types    []eventbus.EventType
	payloads []any
}

func (b *workoutBusSpy) Publish(_ context.Context, typ eventbus.EventType, payload interface{}) error {
	b.types = append(b.types, typ)
	b.payloads = append(b.payloads, payload)
	return nil
}

func (b *workoutBusSpy) Subscribe(context.Context, eventbus.Handler) (func(), error) {
	return func() {}, nil
}

func (b *workoutBusSpy) Close() error { return nil }

func TestCreateRoutineBuildsAggregateAndPublishesEvent(t *testing.T) {
	repo := &fakeWorkoutRepo{}
	auditSpy := &workoutAuditSpy{}
	busSpy := &workoutBusSpy{}
	service := NewService(repo, auditSpy, busSpy)

	routine, err := service.Create(context.Background(), RoutineInput{
		Name:  " Leg day ",
		Notes: " Heavy ",
		Exercises: []ExerciseInput{
			{Name: "Squat", Sets: 3, Reps: intPtr(8), WeightKg: floatPtr(80), RestSeconds: 90},
			{Name: "Plank", Sets: 2, DurationSeconds: intPtr(60), RestSeconds: 30},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if repo.createdRoutine != routine {
		t.Fatal("repository CreateRoutine was not called with the aggregate")
	}
	if routine.Name != "Leg day" || len(routine.Exercises) != 2 {
		t.Fatalf("unexpected routine: %+v", routine)
	}
	for i, exercise := range routine.Exercises {
		if exercise.ID == "" {
			t.Fatalf("exercise %d has no generated id", i)
		}
		if exercise.RoutineID != routine.ID || exercise.Position != i {
			t.Fatalf("exercise %d not linked/positioned: %+v", i, exercise)
		}
	}
	if len(auditSpy.actions) != 1 || auditSpy.actions[0] != audit.ActionWorkoutRoutineCreated {
		t.Fatalf("audit actions = %v", auditSpy.actions)
	}
	if len(busSpy.types) != 1 || busSpy.types[0] != eventbus.EventWorkoutRoutineCreated {
		t.Fatalf("events = %v", busSpy.types)
	}
	payload, ok := busSpy.payloads[0].(RoutineResponse)
	if !ok {
		t.Fatalf("event payload type = %T, want RoutineResponse", busSpy.payloads[0])
	}
	if payload.ID != routine.ID || len(payload.Exercises) != 2 {
		t.Fatalf("unexpected event payload: %+v", payload)
	}
}

func TestCreateRoutineRequiresExercises(t *testing.T) {
	service := NewService(&fakeWorkoutRepo{}, nil, nil)
	if _, err := service.Create(context.Background(), RoutineInput{Name: "Leg day"}); err == nil {
		t.Fatal("expected error for a routine without exercises")
	}
}

func TestCreateRoutinePropagatesValidationError(t *testing.T) {
	service := NewService(&fakeWorkoutRepo{}, nil, nil)
	_, err := service.Create(context.Background(), RoutineInput{
		Name:      "Leg day",
		Exercises: []ExerciseInput{{Name: "   ", Sets: 3, Reps: intPtr(8)}},
	})
	if err == nil {
		t.Fatal("expected error for blank exercise name")
	}
}

func TestUpdateRoutinePreservesProvidedExerciseIDs(t *testing.T) {
	repo := &fakeWorkoutRepo{}
	busSpy := &workoutBusSpy{}
	service := NewService(repo, nil, busSpy)

	routine, err := service.Update(context.Background(), "routine-1", RoutineInput{
		Name: "Push day",
		Exercises: []ExerciseInput{
			{ID: "existing", Name: "Bench", Sets: 4, Reps: intPtr(6), WeightKg: floatPtr(70)},
			{Name: "Dip", Sets: 3, Reps: intPtr(10)},
		},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if repo.updatedRoutine != routine {
		t.Fatal("repository UpdateRoutine was not called")
	}
	if routine.Exercises[0].ID != "existing" {
		t.Fatalf("existing id was lost: %+v", routine.Exercises[0])
	}
	if routine.Exercises[1].ID == "" {
		t.Fatal("new exercise has no generated id")
	}
	if len(busSpy.types) != 1 || busSpy.types[0] != eventbus.EventWorkoutRoutineUpdated {
		t.Fatalf("events = %v", busSpy.types)
	}
}

func TestUpdateRoutinePropagatesNotFound(t *testing.T) {
	service := NewService(&fakeWorkoutRepo{updateErr: ErrNotFound}, nil, nil)
	_, err := service.Update(context.Background(), "missing", RoutineInput{
		Name:      "Push day",
		Exercises: []ExerciseInput{{Name: "Bench", Sets: 4, Reps: intPtr(6)}},
	})
	if err != ErrNotFound {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteRoutinePublishesReference(t *testing.T) {
	repo := &fakeWorkoutRepo{}
	busSpy := &workoutBusSpy{}
	service := NewService(repo, nil, busSpy)

	if err := service.Delete(context.Background(), "routine-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if repo.deletedRoutine != "routine-1" {
		t.Fatal("repository DeleteRoutine not called")
	}
	if len(busSpy.types) != 1 || busSpy.types[0] != eventbus.EventWorkoutRoutineDeleted {
		t.Fatalf("events = %v", busSpy.types)
	}
	payload, ok := busSpy.payloads[0].(map[string]any)
	if !ok || payload["id"] != "routine-1" {
		t.Fatalf("unexpected delete payload: %#v", busSpy.payloads[0])
	}
}

func TestCreateExerciseAppendsAndPublishesAggregate(t *testing.T) {
	existing := &Exercise{ID: "ex-1", RoutineID: "routine-1", Name: "Squat", Position: 0, Sets: 3, Reps: intPtr(8)}
	repo := &fakeWorkoutRepo{
		getRoutine: &Routine{ID: "routine-1", Name: "Leg day", Exercises: []*Exercise{existing}},
	}
	busSpy := &workoutBusSpy{}
	service := NewService(repo, nil, busSpy)

	exercise, err := service.CreateExercise(context.Background(), "routine-1", ExerciseInput{
		Name: "Plank", Sets: 2, DurationSeconds: intPtr(60), RestSeconds: 30,
	})
	if err != nil {
		t.Fatalf("CreateExercise: %v", err)
	}
	if repo.createdExercise != exercise {
		t.Fatal("repository CreateExercise was not called")
	}
	if exercise.Position != 1 || exercise.RoutineID != "routine-1" {
		t.Fatalf("unexpected exercise: %+v", exercise)
	}
	if len(busSpy.types) != 1 || busSpy.types[0] != eventbus.EventWorkoutRoutineUpdated {
		t.Fatalf("events = %v", busSpy.types)
	}
	payload, ok := busSpy.payloads[0].(RoutineResponse)
	if !ok || len(payload.Exercises) != 2 {
		t.Fatalf("unexpected event payload: %#v", busSpy.payloads[0])
	}
}

func TestExerciseMutationsPropagateNotFound(t *testing.T) {
	service := NewService(&fakeWorkoutRepo{getErr: ErrNotFound, updateErr: ErrNotFound, deleteErr: ErrNotFound}, nil, nil)
	ctx := context.Background()

	if _, err := service.CreateExercise(ctx, "missing", ExerciseInput{Name: "Squat", Sets: 3, Reps: intPtr(8)}); err != ErrNotFound {
		t.Fatalf("CreateExercise err = %v, want ErrNotFound", err)
	}
	if _, err := service.UpdateExercise(ctx, "missing", "ex-1", ExerciseInput{Name: "Squat", Sets: 3, Reps: intPtr(8)}); err != ErrNotFound {
		t.Fatalf("UpdateExercise err = %v, want ErrNotFound", err)
	}
	if err := service.DeleteExercise(ctx, "missing", "ex-1"); err != ErrNotFound {
		t.Fatalf("DeleteExercise err = %v, want ErrNotFound", err)
	}
}

func TestDeleteExercisePublishesAggregate(t *testing.T) {
	repo := &fakeWorkoutRepo{getRoutine: &Routine{ID: "routine-1", Name: "Leg day"}}
	busSpy := &workoutBusSpy{}
	service := NewService(repo, nil, busSpy)

	if err := service.DeleteExercise(context.Background(), "routine-1", "ex-1"); err != nil {
		t.Fatalf("DeleteExercise: %v", err)
	}
	if repo.deletedExercise != [2]string{"routine-1", "ex-1"} {
		t.Fatalf("unexpected delete args: %v", repo.deletedExercise)
	}
	if len(busSpy.types) != 1 || busSpy.types[0] != eventbus.EventWorkoutRoutineUpdated {
		t.Fatalf("events = %v", busSpy.types)
	}
}
