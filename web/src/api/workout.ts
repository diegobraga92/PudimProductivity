import { request } from "./client";
import type { components } from "./generated/workouts-v1";

// Types are generated from api/openapi/workouts-v1.yaml (the source of truth).
export type WorkoutRoutine = components["schemas"]["WorkoutRoutine"];
export type WorkoutExercise = components["schemas"]["WorkoutExercise"];
export type WorkoutRoutineRequest = components["schemas"]["WorkoutRoutineRequest"];
export type WorkoutExerciseRequest = components["schemas"]["WorkoutExerciseRequest"];
export type WorkoutCatalogEntry = components["schemas"]["WorkoutCatalogEntry"];

// React Query key for the whole routine list, shared by readers and invalidators.
export const WORKOUTS_KEY = ["workouts"] as const;
// The bundled exercise catalog is static for the lifetime of the page.
export const WORKOUT_CATALOG_KEY = ["workoutCatalog"] as const;

export async function listWorkoutRoutines(): Promise<WorkoutRoutine[]> {
  return request<WorkoutRoutine[]>("/workouts", { action: "load workouts" });
}

export async function listWorkoutExerciseCatalog(): Promise<WorkoutCatalogEntry[]> {
  return request<WorkoutCatalogEntry[]>("/workouts/catalog", {
    action: "load exercise catalog",
  });
}

export async function createWorkoutRoutine(
  req: WorkoutRoutineRequest,
): Promise<WorkoutRoutine> {
  return request<WorkoutRoutine>("/workouts", {
    method: "POST",
    body: JSON.stringify(req),
    action: "create routine",
  });
}

export async function updateWorkoutRoutine(
  routineId: string,
  req: WorkoutRoutineRequest,
): Promise<WorkoutRoutine> {
  return request<WorkoutRoutine>(`/workouts/${routineId}`, {
    method: "PUT",
    body: JSON.stringify(req),
    action: "update routine",
  });
}

export async function deleteWorkoutRoutine(routineId: string): Promise<void> {
  return request<void>(`/workouts/${routineId}`, {
    method: "DELETE",
    action: "delete routine",
  });
}
