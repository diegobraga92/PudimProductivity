import { describe, expect, it } from "vitest";
import type { WorkoutCatalogEntry } from "../api/workout";
import {
  EXERCISE_SUGGESTION_LIMIT,
  exerciseDisplayName,
  exerciseEquipmentKey,
  filterExerciseCatalog,
  normalizeExerciseSearch,
} from "./exerciseCatalog";

function entry(partial: Partial<WorkoutCatalogEntry> & { id: string }): WorkoutCatalogEntry {
  return {
    names: { en: "Barbell Curl", "pt-BR": "Rosca com barra" },
    aliases: ["bicep curl", "rosca direta"],
    category: "strength",
    equipment: "barbell",
    movement_pattern: "curl",
    primary_muscles: ["biceps"],
    ...partial,
  };
}

const catalog = [
  entry({ id: "barbell-curl" }),
  entry({
    id: "triceps-pushdown",
    names: { en: "Triceps Pushdown", "pt-BR": "Tríceps na polia" },
    aliases: ["cable pushdown", "tríceps pulley"],
    equipment: "cable",
    movement_pattern: "extension",
  }),
  entry({
    id: "incline-dumbbell-press",
    names: { en: "Incline Dumbbell Press", "pt-BR": "Supino inclinado com halteres" },
    aliases: ["incline press", "supino inclinado"],
    equipment: "dumbbell",
    movement_pattern: "press",
  }),
  entry({
    id: "leg-press",
    names: { en: "Leg Press", "pt-BR": "Leg press" },
    aliases: ["leg press"],
    equipment: "machine",
    movement_pattern: "squat",
  }),
];

describe("normalizeExerciseSearch", () => {
  it("ignores case, accents, and punctuation", () => {
    expect(normalizeExerciseSearch("  Tríceps-Pulley!! ")).toBe("triceps pulley");
    expect(normalizeExerciseSearch("Rosca  com   barra")).toBe("rosca com barra");
  });
});

describe("exerciseDisplayName", () => {
  it("switches display names without changing the catalog entry", () => {
    expect(exerciseDisplayName(catalog[0], "en")).toBe("Barbell Curl");
    expect(exerciseDisplayName(catalog[0], "pt-BR")).toBe("Rosca com barra");
  });
});

describe("exerciseEquipmentKey", () => {
  it("maps normalized equipment to translation keys", () => {
    expect(exerciseEquipmentKey("ez-bar")).toBe("workouts.equipment.ezBar");
    expect(exerciseEquipmentKey("unknown")).toBe("workouts.equipment.other");
  });
});

describe("filterExerciseCatalog", () => {
  it("matches an English name in English and Portuguese", () => {
    expect(filterExerciseCatalog(catalog, "curl", "en").map((item) => item.id)).toEqual([
      "barbell-curl",
    ]);
    expect(filterExerciseCatalog(catalog, "triceps", "pt-BR").map((item) => item.id)).toEqual([
      "triceps-pushdown",
    ]);
  });

  it("matches accented Portuguese input when accents are omitted", () => {
    expect(filterExerciseCatalog(catalog, "triceps", "en").map((item) => item.id)).toEqual([
      "triceps-pushdown",
    ]);
    expect(filterExerciseCatalog(catalog, "supino inclinado", "en").map((item) => item.id)).toEqual([
      "incline-dumbbell-press",
    ]);
  });

  it("matches aliases in both languages", () => {
    expect(filterExerciseCatalog(catalog, "bicep curl", "en")[0]?.id).toBe("barbell-curl");
    expect(filterExerciseCatalog(catalog, "rosca direta", "pt-BR")[0]?.id).toBe("barbell-curl");
  });

  it("requires every term to match and ranks prefix matches first", () => {
    const results = filterExerciseCatalog(catalog, "barbell curl", "en");
    expect(results[0]?.id).toBe("barbell-curl");
    expect(filterExerciseCatalog(catalog, "barbell incline", "en")).toEqual([]);
  });

  it("is empty for blank queries and respects the suggestion limit", () => {
    expect(filterExerciseCatalog(catalog, "   ", "en")).toEqual([]);

    const many = Array.from({ length: EXERCISE_SUGGESTION_LIMIT + 4 }, (_, index) =>
      entry({
        id: `curl-${index}`,
        names: { en: `Curl ${index}`, "pt-BR": `Rosca ${index}` },
        aliases: [],
      }),
    );
    expect(filterExerciseCatalog(many, "curl", "en")).toHaveLength(EXERCISE_SUGGESTION_LIMIT);
  });
});
