import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import {
  createWorkoutRoutine,
  deleteWorkoutRoutine,
  listWorkoutExerciseCatalog,
  listWorkoutRoutines,
  updateWorkoutRoutine,
  WORKOUT_CATALOG_KEY,
  WORKOUTS_KEY,
  type WorkoutExercise,
  type WorkoutExerciseRequest,
  type WorkoutRoutine,
  type WorkoutRoutineRequest,
} from "../api/workout";
import ExerciseNameInput from "../components/ExerciseNameInput";
import { DumbbellIcon } from "../components/icons";
import Modal from "../components/Modal";
import { useConfirm } from "../components/useConfirm";
import { useI18n } from "../i18n";

/** Editable state for one exercise row; numbers stay strings so inputs can be cleared. */
interface ExerciseDraft {
  key: string;
  id?: string;
  name: string;
  sets: string;
  reps: string;
  weight: string;
  duration: string;
  rest: string;
}

/** Client-side validation mirrors the backend bounds from workout/domain.go. */
function toDraft(exercise: WorkoutExercise): ExerciseDraft {
  return {
    key: exercise.id,
    id: exercise.id,
    name: exercise.name,
    sets: String(exercise.sets),
    reps: exercise.reps === null ? "" : String(exercise.reps),
    weight: exercise.weight_kg === null ? "" : String(exercise.weight_kg),
    duration: exercise.duration_seconds === null ? "" : String(exercise.duration_seconds),
    rest: String(exercise.rest_seconds),
  };
}

/** Stable React keys for new rows without relying on crypto in insecure contexts. */
let nextDraftKey = 0;

function emptyDraft(): ExerciseDraft {
  nextDraftKey += 1;
  return {
    key: `draft-${nextDraftKey}`,
    name: "",
    sets: "3",
    reps: "10",
    weight: "",
    duration: "",
    rest: "60",
  };
}

/** Formats a per-set duration as m:ss (or plain seconds under a minute). */
function formatDuration(seconds: number): string {
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  return `${minutes}:${String(seconds % 60).padStart(2, "0")}`;
}

function summaryLabel(t: ReturnType<typeof useI18n>["t"], exercise: WorkoutExercise): string {
  const work =
    exercise.duration_seconds !== null
      ? formatDuration(exercise.duration_seconds)
      : String(exercise.reps ?? "—");
  const parts = [`${exercise.sets} × ${work}`];
  if (exercise.weight_kg !== null) parts.push(`${exercise.weight_kg} kg`);
  parts.push(t("workouts.restSummary", { seconds: exercise.rest_seconds }));
  return parts.join(" · ");
}

export default function Workout() {
  const { t } = useI18n();
  const queryClient = useQueryClient();
  const confirm = useConfirm();
  const [editor, setEditor] = useState<{ routine: WorkoutRoutine | null } | null>(null);
  const [error, setError] = useState<string | null>(null);

  const { data: routines = [], isLoading } = useQuery({
    queryKey: WORKOUTS_KEY,
    queryFn: listWorkoutRoutines,
  });

  const deleteMut = useMutation({
    mutationFn: (routineId: string) => deleteWorkoutRoutine(routineId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: WORKOUTS_KEY });
      setError(null);
    },
    onError: (err: Error) => setError(err.message),
  });

  async function handleDelete(routine: WorkoutRoutine) {
    const confirmed = await confirm({
      title: t("workouts.deleteTitle"),
      message: t("workouts.deleteMessage", { name: routine.name }),
      confirmLabel: t("common.delete"),
      confirmVariant: "danger",
    });
    if (confirmed) {
      setError(null);
      deleteMut.mutate(routine.id);
    }
  }

  return (
    <div className="animate-fade-in">
      <div
        className="flex-center"
        style={{ justifyContent: "space-between", marginBottom: "var(--space-sm)" }}
      >
        <h2 className="page-heading" style={{ marginBottom: 0 }}>
          <DumbbellIcon size={24} /> {t("workouts.title")}
        </h2>
        <button className="btn btn-primary" onClick={() => setEditor({ routine: null })}>
          {t("workouts.newRoutine")}
        </button>
      </div>

      <p
        className="text-sm text-secondary"
        style={{ marginTop: 0, marginBottom: "var(--space-lg)" }}
      >
        {t("workouts.subtitle")}
      </p>

      {error && <p className="error-text text-sm">{error}</p>}

      {isLoading && <p className="text-sm text-secondary">{t("workouts.loading")}</p>}

      {!isLoading && routines.length === 0 && (
        <div className="empty-state">
          <div className="empty-state-icon">🏋️</div>
          <p className="empty-state-text">{t("workouts.empty")}</p>
        </div>
      )}

      <div className="workout-grid">
        {routines.map((routine) => (
          <article key={routine.id} className="card workout-card">
            <div className="workout-card-head">
              <div>
                <h3 className="card-title">{routine.name}</h3>
                <span className="text-sm text-secondary">
                  {routine.exercises.length === 1
                    ? t("workouts.exerciseCountOne", { count: routine.exercises.length })
                    : t("workouts.exerciseCount", { count: routine.exercises.length })}
                </span>
              </div>
              <div className="workout-card-actions">
                <button
                  className="btn btn-sm"
                  aria-label={t("workouts.editAria", { name: routine.name })}
                  onClick={() => setEditor({ routine })}
                >
                  {t("common.edit")}
                </button>
                <button
                  className="btn btn-danger btn-sm"
                  aria-label={t("workouts.deleteAria", { name: routine.name })}
                  disabled={deleteMut.isPending}
                  onClick={() => handleDelete(routine)}
                >
                  {t("common.delete")}
                </button>
              </div>
            </div>

            {routine.notes && <p className="workout-notes">{routine.notes}</p>}

            <ol className="workout-exercises">
              {routine.exercises.map((exercise) => (
                <li key={exercise.id} className="workout-exercise-row">
                  <span className="workout-exercise-name">{exercise.name}</span>
                  <span className="workout-exercise-summary">{summaryLabel(t, exercise)}</span>
                </li>
              ))}
            </ol>
          </article>
        ))}
      </div>

      {editor && <RoutineModal routine={editor.routine} onClose={() => setEditor(null)} />}
    </div>
  );
}

interface RoutineModalProps {
  /** Null creates a new routine; otherwise the routine being replaced. */
  routine: WorkoutRoutine | null;
  onClose: () => void;
}

function RoutineModal({ routine, onClose }: RoutineModalProps) {
  const { t } = useI18n();
  const queryClient = useQueryClient();
  const existing = routine;
  const [name, setName] = useState(existing?.name ?? "");
  const [notes, setNotes] = useState(existing?.notes ?? "");
  const [exercises, setExercises] = useState<ExerciseDraft[]>(() =>
    existing && existing.exercises.length > 0
      ? existing.exercises.map(toDraft)
      : [emptyDraft()],
  );
  const [error, setError] = useState<string | null>(null);

  const { data: catalog = [] } = useQuery({
    queryKey: WORKOUT_CATALOG_KEY,
    queryFn: listWorkoutExerciseCatalog,
    staleTime: Infinity,
    retry: 1,
  });

  const saveMut = useMutation({
    mutationFn: (req: WorkoutRoutineRequest) =>
      existing
        ? updateWorkoutRoutine(existing.id, req)
        : createWorkoutRoutine(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: WORKOUTS_KEY });
      onClose();
    },
    onError: (err: Error) => setError(err.message),
  });

  function updateRow(key: string, field: keyof Omit<ExerciseDraft, "key" | "id">, value: string) {
    setExercises((rows) => rows.map((row) => (row.key === key ? { ...row, [field]: value } : row)));
  }

  function addRow() {
    setExercises((rows) => [...rows, emptyDraft()]);
  }

  function removeRow(key: string) {
    setExercises((rows) => (rows.length > 1 ? rows.filter((row) => row.key !== key) : rows));
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault();

    if (!name.trim()) {
      setError(t("workouts.validationName"));
      return;
    }
    if (name.trim().length > 120) {
      setError(t("workouts.validationNameLength"));
      return;
    }
    if (notes.trim().length > 2000) {
      setError(t("workouts.validationNotesLength"));
      return;
    }
    if (exercises.length === 0) {
      setError(t("workouts.validationExercises"));
      return;
    }

    const payloadExercises: WorkoutExerciseRequest[] = [];

    for (let index = 0; index < exercises.length; index += 1) {
      const row = exercises[index];
      const label = t("workouts.exerciseNumber", { number: index + 1 });
      const trimmedName = row.name.trim();
      const sets = Number(row.sets);
      const reps = row.reps.trim() === "" ? null : Number(row.reps);
      const weight = row.weight.trim() === "" ? null : Number(row.weight);
      const duration = row.duration.trim() === "" ? null : Number(row.duration);
      const rest = row.rest.trim() === "" ? 0 : Number(row.rest);

      if (!trimmedName) {
        setError(`${label}: ${t("workouts.validationExerciseName")}`);
        return;
      }
      if (!Number.isInteger(sets) || sets < 1 || sets > 100) {
        setError(`${label}: ${t("workouts.validationSets")}`);
        return;
      }
      if (reps !== null && (!Number.isInteger(reps) || reps < 1 || reps > 10000)) {
        setError(`${label}: ${t("workouts.validationReps")}`);
        return;
      }
      if (duration !== null && (!Number.isInteger(duration) || duration < 1 || duration > 86400)) {
        setError(`${label}: ${t("workouts.validationDuration")}`);
        return;
      }
      if (reps === null && duration === null) {
        setError(`${label}: ${t("workouts.validationWork")}`);
        return;
      }
      if (weight !== null && (!Number.isFinite(weight) || weight < 0 || weight > 10000)) {
        setError(`${label}: ${t("workouts.validationWeight")}`);
        return;
      }
      if (!Number.isInteger(rest) || rest < 0 || rest > 3600) {
        setError(`${label}: ${t("workouts.validationRest")}`);
        return;
      }

      const request: WorkoutExerciseRequest = {
        name: trimmedName,
        sets,
        reps,
        weight_kg: weight,
        duration_seconds: duration,
        rest_seconds: rest,
      };
      if (row.id) request.id = row.id;
      payloadExercises.push(request);
    }

    setError(null);
    saveMut.mutate({
      name: name.trim(),
      notes: notes.trim(),
      exercises: payloadExercises,
    });
  }

  return (
    <Modal
      onClose={onClose}
      maxWidth={760}
      ariaLabel={existing ? t("workouts.editTitle") : t("workouts.newTitle")}
    >
      <form onSubmit={handleSubmit}>
        <h3 className="modal-title">
          {existing ? t("workouts.editTitle") : t("workouts.newTitle")}
        </h3>

        <label className="workout-field">
          <span>{t("workouts.name")}</span>
          <input
            className="input"
            value={name}
            maxLength={120}
            placeholder={t("workouts.namePlaceholder")}
            onChange={(e) => setName(e.target.value)}
          />
        </label>

        <label className="workout-field">
          <span>{t("workouts.notes")}</span>
          <textarea
            className="input"
            rows={2}
            value={notes}
            maxLength={2000}
            placeholder={t("workouts.notesPlaceholder")}
            onChange={(e) => setNotes(e.target.value)}
          />
        </label>

        <div className="workout-editor-head">
          <span>{t("workouts.exercises")}</span>
          <button type="button" className="btn btn-sm" onClick={addRow}>
            + {t("workouts.addExercise")}
          </button>
        </div>

        <p className="text-sm text-secondary" style={{ marginTop: 0 }}>
          {t("workouts.exerciseHint")}
        </p>

        {exercises.map((row, index) => (
          <div
            key={row.key}
            className="workout-editor-row"
            role="group"
            aria-label={t("workouts.exerciseNumber", { number: index + 1 })}
          >
            <div className="workout-editor-row-head">
              <span>#{index + 1}</span>
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                disabled={exercises.length === 1}
                aria-label={t("workouts.removeExerciseAria", { number: index + 1 })}
                onClick={() => removeRow(row.key)}
              >
                🗑
              </button>
            </div>

            <div className="workout-editor-grid">
              <div className="workout-field workout-field-name">
                <label htmlFor={`exercise-name-${row.key}`}>{t("workouts.exerciseName")}</label>
                <ExerciseNameInput
                  id={`exercise-name-${row.key}`}
                  value={row.name}
                  placeholder={t("workouts.exerciseNamePlaceholder")}
                  catalog={catalog}
                  onChange={(value) => updateRow(row.key, "name", value)}
                />
              </div>

              <label className="workout-field">
                <span>{t("workouts.sets")}</span>
                <input
                  className="input"
                  type="number"
                  min={1}
                  max={100}
                  value={row.sets}
                  onChange={(e) => updateRow(row.key, "sets", e.target.value)}
                />
              </label>

              <label className="workout-field">
                <span>{t("workouts.reps")}</span>
                <input
                  className="input"
                  type="number"
                  min={1}
                  max={10000}
                  placeholder={t("workouts.optional")}
                  value={row.reps}
                  onChange={(e) => updateRow(row.key, "reps", e.target.value)}
                />
              </label>

              <label className="workout-field">
                <span>{t("workouts.weight")}</span>
                <input
                  className="input"
                  type="number"
                  min={0}
                  max={10000}
                  step="0.01"
                  placeholder={t("workouts.optional")}
                  value={row.weight}
                  onChange={(e) => updateRow(row.key, "weight", e.target.value)}
                />
              </label>

              <label className="workout-field">
                <span>{t("workouts.duration")}</span>
                <input
                  className="input"
                  type="number"
                  min={1}
                  max={86400}
                  placeholder={t("workouts.optional")}
                  value={row.duration}
                  onChange={(e) => updateRow(row.key, "duration", e.target.value)}
                />
              </label>

              <label className="workout-field">
                <span>{t("workouts.rest")}</span>
                <input
                  className="input"
                  type="number"
                  min={0}
                  max={3600}
                  value={row.rest}
                  onChange={(e) => updateRow(row.key, "rest", e.target.value)}
                />
              </label>
            </div>
          </div>
        ))}

        {error && <p className="error-text text-sm">{error}</p>}

        <div className="modal-actions">
          <button type="button" className="btn" onClick={onClose}>
            {t("common.cancel")}
          </button>
          <button type="submit" className="btn btn-primary" disabled={saveMut.isPending}>
            {saveMut.isPending
              ? t("common.saving")
              : existing
                ? t("common.save")
                : t("workouts.create")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
