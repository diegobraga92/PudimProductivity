import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { WorkoutRoutineRequest } from "./workout";

const storage = new Map<string, string>();
const storageStub = {
  getItem: (key: string) => storage.get(key) ?? null,
  setItem: (key: string, value: string) => {
    storage.set(key, String(value));
  },
  removeItem: (key: string) => {
    storage.delete(key);
  },
  clear: () => {
    storage.clear();
  },
};

// config.ts reads window at module load, so the globals must exist first.
vi.stubGlobal("window", { location: { origin: "http://localhost:3000" } });
vi.stubGlobal("localStorage", storageStub);

const workouts = await import("./workout");

function fetchResponse(status: number, body?: unknown) {
  return vi.fn<(input: RequestInfo | URL, init?: RequestInit) => Promise<unknown>>(async () => ({
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  }));
}

const routine = {
  id: "00000000-0000-0000-0000-000000000001",
  name: "Upper body A",
  notes: "",
  exercises: [],
  created_at: "2026-08-09T12:00:00Z",
  updated_at: "2026-08-09T12:00:00Z",
};

const catalogEntry = {
  id: "barbell-curl",
  names: { en: "Barbell Curl", "pt-BR": "Rosca com barra" },
  aliases: ["bicep curl", "rosca direta"],
  category: "strength",
  equipment: "barbell",
  movement_pattern: "curl",
  primary_muscles: ["biceps"],
};

const request: WorkoutRoutineRequest = {
  name: "Upper body A",
  notes: "",
  exercises: [
    {
      name: "Bench press",
      sets: 4,
      reps: 8,
      weight_kg: 80.5,
      duration_seconds: null,
      rest_seconds: 90,
    },
  ],
};

describe("workout API", () => {
  beforeEach(() => {
    storage.clear();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.stubGlobal("window", { location: { origin: "http://localhost:3000" } });
    vi.stubGlobal("localStorage", storageStub);
  });

  it("lists routines under the versioned workouts path", async () => {
    const fetchMock = fetchResponse(200, [routine]);
    vi.stubGlobal("fetch", fetchMock);

    await expect(workouts.listWorkoutRoutines()).resolves.toEqual([routine]);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/v1/workouts",
      expect.objectContaining({ headers: expect.objectContaining({ "Content-Type": "application/json" }) }),
    );
  });

  it("lists the exercise catalog under the workouts catalog path", async () => {
    const fetchMock = fetchResponse(200, [catalogEntry]);
    vi.stubGlobal("fetch", fetchMock);

    await expect(workouts.listWorkoutExerciseCatalog()).resolves.toEqual([catalogEntry]);
    expect(fetchMock.mock.calls[0][0]).toBe("/api/v1/workouts/catalog");
  });

  it("POSTs the full routine payload when creating", async () => {
    const fetchMock = fetchResponse(201, routine);
    vi.stubGlobal("fetch", fetchMock);

    await workouts.createWorkoutRoutine(request);

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/api/v1/workouts");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(String(init?.body))).toEqual(request);
  });

  it("PUTs a replacement payload to the routine id", async () => {
    const fetchMock = fetchResponse(200, routine);
    vi.stubGlobal("fetch", fetchMock);

    await workouts.updateWorkoutRoutine("routine-1", request);

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/api/v1/workouts/routine-1");
    expect(init?.method).toBe("PUT");
    expect(JSON.parse(String(init?.body))).toEqual(request);
  });

  it("accepts the 204 returned by delete", async () => {
    const fetchMock = fetchResponse(204);
    vi.stubGlobal("fetch", fetchMock);

    await expect(workouts.deleteWorkoutRoutine("routine-1")).resolves.toBeUndefined();
    expect(fetchMock.mock.calls[0][0]).toBe("/api/v1/workouts/routine-1");
    expect(fetchMock.mock.calls[0][1]?.method).toBe("DELETE");
  });

  it("surfaces the backend validation message", async () => {
    const fetchMock = fetchResponse(400, { error: "exercise 1: name is required" });
    vi.stubGlobal("fetch", fetchMock);

    await expect(workouts.createWorkoutRoutine(request)).rejects.toThrow(
      "exercise 1: name is required",
    );
  });
});
