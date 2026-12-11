import type { WorkoutCatalogEntry } from "../api/workout";
import type { Language } from "../i18n/translations";

/** Maximum number of suggestions rendered in the combobox. */
export const EXERCISE_SUGGESTION_LIMIT = 8;

const DIACRITICS = /[\u0300-\u036f]/g;

const EQUIPMENT_KEYS: Record<string, string> = {
  barbell: "workouts.equipment.barbell",
  bodyweight: "workouts.equipment.bodyweight",
  cable: "workouts.equipment.cable",
  dumbbell: "workouts.equipment.dumbbell",
  "ez-bar": "workouts.equipment.ezBar",
  kettlebell: "workouts.equipment.kettlebell",
  machine: "workouts.equipment.machine",
  other: "workouts.equipment.other",
};

/** Lowercases, strips accents/punctuation, and collapses whitespace for search. */
export function normalizeExerciseSearch(value: string): string {
  return value
    .normalize("NFD")
    .replace(DIACRITICS, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, " ")
    .trim();
}

/** Picks the localized display name without refetching the catalog. */
export function exerciseDisplayName(entry: WorkoutCatalogEntry, language: Language): string {
  return language === "pt-BR" ? entry.names["pt-BR"] : entry.names.en;
}

/** Translation key for the equipment badge shown in suggestions. */
export function exerciseEquipmentKey(equipment: string): string {
  return EQUIPMENT_KEYS[equipment] ?? "workouts.equipment.other";
}

/**
 * Filters the catalog by all query terms across English names, Portuguese names,
 * and aliases. Exact/prefix matches rank above substring-only matches.
 */
export function filterExerciseCatalog(
  catalog: WorkoutCatalogEntry[],
  query: string,
  language: Language,
  limit = EXERCISE_SUGGESTION_LIMIT,
): WorkoutCatalogEntry[] {
  const normalizedQuery = normalizeExerciseSearch(query);
  if (!normalizedQuery) return [];

  const terms = normalizedQuery.split(" ");
  const phrase = terms.join(" ");
  const scored: { entry: WorkoutCatalogEntry; rank: number; display: string }[] = [];

  for (const entry of catalog) {
    const display = exerciseDisplayName(entry, language);
    const displayNormalized = normalizeExerciseSearch(display);
    const searchable = [entry.names.en, entry.names["pt-BR"], ...entry.aliases].map(
      normalizeExerciseSearch,
    );

    if (!terms.every((term) => searchable.some((value) => value.includes(term)))) continue;

    let rank = 4;
    if (displayNormalized === phrase) rank = 0;
    else if (displayNormalized.startsWith(phrase)) rank = 1;
    else if (searchable.some((value) => value.startsWith(phrase))) rank = 2;
    else if (displayNormalized.includes(phrase)) rank = 3;

    scored.push({ entry, rank, display });
  }

  scored.sort(
    (a, b) =>
      a.rank - b.rank ||
      a.display.localeCompare(b.display, language, { sensitivity: "base" }),
  );

  return scored.slice(0, limit).map(({ entry }) => entry);
}
