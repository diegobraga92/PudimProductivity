package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	workoutdomain "github.com/diegobraga92/pudimproductivity/backend/internal/contexts/productivity/workout"
)

// WorkoutRepository persists workout routines and their ordered exercises.
type WorkoutRepository struct {
	pool *pgxpool.Pool
}

func NewWorkoutRepository(pool *pgxpool.Pool) *WorkoutRepository {
	return &WorkoutRepository{pool: pool}
}

const workoutRoutineColumns = `id, name, notes, created_at, updated_at`

const workoutExerciseColumns = `id, routine_id, name, position, sets, reps, weight_kg, duration_seconds, rest_seconds, created_at, updated_at`

func scanWorkoutRoutine(scanner interface{ Scan(dest ...any) error }) (*workoutdomain.Routine, error) {
	routine := &workoutdomain.Routine{}
	if err := scanner.Scan(&routine.ID, &routine.Name, &routine.Notes, &routine.CreatedAt, &routine.UpdatedAt); err != nil {
		return nil, err
	}
	return routine, nil
}

func scanWorkoutExercise(scanner interface{ Scan(dest ...any) error }) (*workoutdomain.Exercise, error) {
	exercise := &workoutdomain.Exercise{}
	if err := scanner.Scan(
		&exercise.ID, &exercise.RoutineID, &exercise.Name, &exercise.Position, &exercise.Sets,
		&exercise.Reps, &exercise.WeightKg, &exercise.DurationSeconds, &exercise.RestSeconds,
		&exercise.CreatedAt, &exercise.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return exercise, nil
}

func (r *WorkoutRepository) ListRoutines(ctx context.Context) ([]*workoutdomain.Routine, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+workoutRoutineColumns+`
		FROM workout_routines
		ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list workout routines: %w", err)
	}
	defer rows.Close()

	byID := make(map[string]*workoutdomain.Routine)
	out := make([]*workoutdomain.Routine, 0)
	for rows.Next() {
		routine, err := scanWorkoutRoutine(rows)
		if err != nil {
			return nil, err
		}
		routine.Exercises = []*workoutdomain.Exercise{}
		out = append(out, routine)
		byID[routine.ID] = routine
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}

	exerciseRows, err := r.pool.Query(ctx, `
		SELECT `+workoutExerciseColumns+`
		FROM workout_exercises
		ORDER BY routine_id, position, created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list workout exercises: %w", err)
	}
	defer exerciseRows.Close()

	for exerciseRows.Next() {
		exercise, err := scanWorkoutExercise(exerciseRows)
		if err != nil {
			return nil, err
		}
		if routine, ok := byID[exercise.RoutineID]; ok {
			routine.Exercises = append(routine.Exercises, exercise)
		}
	}
	return out, exerciseRows.Err()
}

func (r *WorkoutRepository) GetRoutine(ctx context.Context, id string) (*workoutdomain.Routine, error) {
	routine, err := scanWorkoutRoutine(r.pool.QueryRow(ctx, `
		SELECT `+workoutRoutineColumns+`
		FROM workout_routines
		WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, workoutdomain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get workout routine: %w", err)
	}

	exercises, err := r.listExercises(ctx, id)
	if err != nil {
		return nil, err
	}
	routine.Exercises = exercises
	return routine, nil
}

func (r *WorkoutRepository) listExercises(ctx context.Context, routineID string) ([]*workoutdomain.Exercise, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+workoutExerciseColumns+`
		FROM workout_exercises
		WHERE routine_id = $1
		ORDER BY position, created_at, id`, routineID)
	if err != nil {
		return nil, fmt.Errorf("list workout exercises: %w", err)
	}
	defer rows.Close()

	out := make([]*workoutdomain.Exercise, 0)
	for rows.Next() {
		exercise, err := scanWorkoutExercise(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, exercise)
	}
	return out, rows.Err()
}

func (r *WorkoutRepository) CreateRoutine(ctx context.Context, routine *workoutdomain.Routine) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := tx.QueryRow(ctx, `
		INSERT INTO workout_routines (id, name, notes)
		VALUES ($1, $2, $3)
		RETURNING created_at, updated_at`,
		routine.ID, routine.Name, routine.Notes,
	).Scan(&routine.CreatedAt, &routine.UpdatedAt); err != nil {
		return fmt.Errorf("insert workout routine: %w", err)
	}

	for _, exercise := range routine.Exercises {
		if err := insertWorkoutExercise(ctx, tx, exercise); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *WorkoutRepository) UpdateRoutine(ctx context.Context, routine *workoutdomain.Routine) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		UPDATE workout_routines
		SET name = $2, notes = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING created_at, updated_at`,
		routine.ID, routine.Name, routine.Notes,
	).Scan(&routine.CreatedAt, &routine.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return workoutdomain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update workout routine: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM workout_exercises WHERE routine_id = $1`, routine.ID); err != nil {
		return fmt.Errorf("replace workout exercises: %w", err)
	}
	for _, exercise := range routine.Exercises {
		if err := insertWorkoutExercise(ctx, tx, exercise); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *WorkoutRepository) DeleteRoutine(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM workout_routines WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete workout routine: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return workoutdomain.ErrNotFound
	}
	return nil
}

func (r *WorkoutRepository) CreateExercise(ctx context.Context, routine *workoutdomain.Routine, exercise *workoutdomain.Exercise) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := insertWorkoutExercise(ctx, tx, exercise); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE workout_routines SET updated_at = NOW() WHERE id = $1`, routine.ID); err != nil {
		return fmt.Errorf("touch workout routine: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *WorkoutRepository) UpdateExercise(ctx context.Context, routineID string, exercise *workoutdomain.Exercise) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		UPDATE workout_exercises SET
			name = $3, sets = $4, reps = $5, weight_kg = $6,
			duration_seconds = $7, rest_seconds = $8, updated_at = NOW()
		WHERE id = $1 AND routine_id = $2
		RETURNING position, created_at, updated_at`,
		exercise.ID, routineID, exercise.Name, exercise.Sets, exercise.Reps,
		exercise.WeightKg, exercise.DurationSeconds, exercise.RestSeconds,
	).Scan(&exercise.Position, &exercise.CreatedAt, &exercise.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return workoutdomain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update workout exercise: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE workout_routines SET updated_at = NOW() WHERE id = $1`, routineID); err != nil {
		return fmt.Errorf("touch workout routine: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *WorkoutRepository) DeleteExercise(ctx context.Context, routineID, exerciseID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var position int
	err = tx.QueryRow(ctx, `
		DELETE FROM workout_exercises
		WHERE id = $1 AND routine_id = $2
		RETURNING position`, exerciseID, routineID).Scan(&position)
	if errors.Is(err, pgx.ErrNoRows) {
		return workoutdomain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete workout exercise: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE workout_exercises
		SET position = position - 1
		WHERE routine_id = $1 AND position > $2`, routineID, position); err != nil {
		return fmt.Errorf("compact workout exercise positions: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE workout_routines SET updated_at = NOW() WHERE id = $1`, routineID); err != nil {
		return fmt.Errorf("touch workout routine: %w", err)
	}
	return tx.Commit(ctx)
}

func insertWorkoutExercise(ctx context.Context, tx pgx.Tx, exercise *workoutdomain.Exercise) error {
	if err := tx.QueryRow(ctx, `
		INSERT INTO workout_exercises (
			id, routine_id, name, position, sets, reps, weight_kg,
			duration_seconds, rest_seconds
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at`,
		exercise.ID, exercise.RoutineID, exercise.Name, exercise.Position, exercise.Sets,
		exercise.Reps, exercise.WeightKg, exercise.DurationSeconds, exercise.RestSeconds,
	).Scan(&exercise.CreatedAt, &exercise.UpdatedAt); err != nil {
		return fmt.Errorf("insert workout exercise: %w", err)
	}
	return nil
}
