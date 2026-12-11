package postgres_test

import (
	"testing"

	workoutdomain "github.com/diegobraga92/pudimproductivity/backend/internal/contexts/productivity/workout"
	"github.com/diegobraga92/pudimproductivity/backend/internal/infrastructure/postgres"
	"github.com/diegobraga92/pudimproductivity/backend/internal/infrastructure/postgres/postgrestest"
)

func TestWorkoutRepository_RoutineAndExerciseLifecycle(t *testing.T) {
	postgrestest.SkipIfShort(t)
	ctx, pool := postgrestest.SetupPool(t)
	repo := postgres.NewWorkoutRepository(pool)

	reps := 8
	weight := 82.5
	exerciseOne, err := workoutdomain.NewExercise(
		"bbbbbbbb-0000-0000-0000-000000000001", "aaaaaaaa-0000-0000-0000-000000000001",
		"Back squat", 0, 3, &reps, &weight, nil, 90,
	)
	if err != nil {
		t.Fatalf("NewExercise: %v", err)
	}
	seconds := 60
	exerciseTwo, err := workoutdomain.NewExercise(
		"bbbbbbbb-0000-0000-0000-000000000002", "aaaaaaaa-0000-0000-0000-000000000001",
		"Plank", 1, 2, nil, nil, &seconds, 30,
	)
	if err != nil {
		t.Fatalf("NewExercise: %v", err)
	}
	routine, err := workoutdomain.NewRoutine(
		"aaaaaaaa-0000-0000-0000-000000000001", "Leg day", "Heavy lower body",
		[]*workoutdomain.Exercise{exerciseOne, exerciseTwo},
	)
	if err != nil {
		t.Fatalf("NewRoutine: %v", err)
	}
	if err := repo.CreateRoutine(ctx, routine); err != nil {
		t.Fatalf("CreateRoutine: %v", err)
	}
	if routine.CreatedAt.IsZero() || routine.UpdatedAt.IsZero() {
		t.Fatal("CreateRoutine did not fill timestamps")
	}
	if routine.Exercises[0].CreatedAt.IsZero() || routine.Exercises[1].CreatedAt.IsZero() {
		t.Fatal("CreateRoutine did not fill exercise timestamps")
	}

	listed, err := repo.ListRoutines(ctx)
	if err != nil {
		t.Fatalf("ListRoutines: %v", err)
	}
	if len(listed) != 1 || len(listed[0].Exercises) != 2 {
		t.Fatalf("ListRoutines = %+v, want one routine with two exercises", listed)
	}
	if listed[0].Exercises[0].Name != "Back squat" || listed[0].Exercises[1].Position != 1 {
		t.Fatalf("exercise order not preserved: %+v", listed[0].Exercises)
	}
	if listed[0].Exercises[0].WeightKg == nil || *listed[0].Exercises[0].WeightKg != 82.5 {
		t.Fatalf("weight round-trip failed: %+v", listed[0].Exercises[0].WeightKg)
	}

	got, err := repo.GetRoutine(ctx, routine.ID)
	if err != nil {
		t.Fatalf("GetRoutine: %v", err)
	}
	if got.Name != "Leg day" || len(got.Exercises) != 2 {
		t.Fatalf("unexpected routine: %+v", got)
	}

	newReps := 10
	replacement, err := workoutdomain.NewExercise(
		"bbbbbbbb-0000-0000-0000-000000000003", routine.ID,
		"Leg press", 0, 4, &newReps, nil, nil, 60,
	)
	if err != nil {
		t.Fatalf("NewExercise: %v", err)
	}
	got.Exercises = []*workoutdomain.Exercise{exerciseOne, replacement}
	got.Notes = "Updated"
	if err := repo.UpdateRoutine(ctx, got); err != nil {
		t.Fatalf("UpdateRoutine: %v", err)
	}
	got, err = repo.GetRoutine(ctx, routine.ID)
	if err != nil {
		t.Fatalf("GetRoutine after update: %v", err)
	}
	if got.Notes != "Updated" || len(got.Exercises) != 2 || got.Exercises[1].Name != "Leg press" {
		t.Fatalf("routine update not persisted: %+v", got)
	}

	added, err := workoutdomain.NewExercise(
		"bbbbbbbb-0000-0000-0000-000000000004", routine.ID,
		"Calf raise", 2, 3, &newReps, nil, nil, 45,
	)
	if err != nil {
		t.Fatalf("NewExercise: %v", err)
	}
	if err := repo.CreateExercise(ctx, got, added); err != nil {
		t.Fatalf("CreateExercise: %v", err)
	}
	got, err = repo.GetRoutine(ctx, routine.ID)
	if err != nil {
		t.Fatalf("GetRoutine after exercise create: %v", err)
	}
	if len(got.Exercises) != 3 || got.Exercises[2].Name != "Calf raise" || got.Exercises[2].Position != 2 {
		t.Fatalf("exercise create not persisted: %+v", got.Exercises)
	}

	added.Sets = 5
	if err := repo.UpdateExercise(ctx, routine.ID, added); err != nil {
		t.Fatalf("UpdateExercise: %v", err)
	}
	got, err = repo.GetRoutine(ctx, routine.ID)
	if err != nil {
		t.Fatalf("GetRoutine after exercise update: %v", err)
	}
	if got.Exercises[2].Sets != 5 {
		t.Fatalf("exercise update not persisted: %+v", got.Exercises[2])
	}

	if err := repo.DeleteExercise(ctx, routine.ID, got.Exercises[1].ID); err != nil {
		t.Fatalf("DeleteExercise: %v", err)
	}
	got, err = repo.GetRoutine(ctx, routine.ID)
	if err != nil {
		t.Fatalf("GetRoutine after exercise delete: %v", err)
	}
	if len(got.Exercises) != 2 || got.Exercises[1].Position != 1 {
		t.Fatalf("positions not compacted: %+v", got.Exercises)
	}
	if err := repo.DeleteExercise(ctx, routine.ID, "bbbbbbbb-0000-0000-0000-000000000099"); err != workoutdomain.ErrNotFound {
		t.Fatalf("DeleteExercise missing: want ErrNotFound, got %v", err)
	}

	if err := repo.DeleteRoutine(ctx, routine.ID); err != nil {
		t.Fatalf("DeleteRoutine: %v", err)
	}
	if _, err := repo.GetRoutine(ctx, routine.ID); err != workoutdomain.ErrNotFound {
		t.Fatalf("GetRoutine deleted: want ErrNotFound, got %v", err)
	}
	if err := repo.DeleteRoutine(ctx, routine.ID); err != workoutdomain.ErrNotFound {
		t.Fatalf("second DeleteRoutine: want ErrNotFound, got %v", err)
	}
}
