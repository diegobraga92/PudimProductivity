import { useMemo, useRef, useState, type KeyboardEvent } from "react";
import type { WorkoutCatalogEntry } from "../api/workout";
import { useI18n } from "../i18n";
import {
  exerciseDisplayName,
  exerciseEquipmentKey,
  filterExerciseCatalog,
} from "../utils/exerciseCatalog";

interface ExerciseNameInputProps {
  id: string;
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  catalog: WorkoutCatalogEntry[];
}

/**
 * Free-text exercise name input with an accessible suggestion list.
 *
 * The input remains a normal controlled text field: selecting a suggestion only
 * fills its value, so users can always type an exercise that is not in the
 * bundled catalog.
 */
export default function ExerciseNameInput({
  id,
  value,
  onChange,
  placeholder,
  catalog,
}: ExerciseNameInputProps) {
  const { t, lang } = useI18n();
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(-1);
  const wrapperRef = useRef<HTMLDivElement>(null);

  const suggestions = useMemo(
    () => filterExerciseCatalog(catalog, value, lang),
    [catalog, value, lang],
  );
  const showList = open && value.trim().length > 0 && catalog.length > 0;
  const activeId =
    showList && activeIndex >= 0 && activeIndex < suggestions.length
      ? `${id}-option-${activeIndex}`
      : undefined;

  function select(entry: WorkoutCatalogEntry) {
    onChange(exerciseDisplayName(entry, lang));
    setOpen(false);
    setActiveIndex(-1);
  }

  function handleChange(next: string) {
    onChange(next);
    setOpen(true);
    setActiveIndex(-1);
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      if (!showList) {
        setOpen(true);
        setActiveIndex(0);
        return;
      }
      setActiveIndex((index) => (index < suggestions.length - 1 ? index + 1 : 0));
      return;
    }

    if (event.key === "ArrowUp") {
      event.preventDefault();
      if (!showList) {
        setOpen(true);
        setActiveIndex(suggestions.length - 1);
        return;
      }
      setActiveIndex((index) => (index <= 0 ? suggestions.length - 1 : index - 1));
      return;
    }

    if (event.key === "Enter" && showList && activeIndex >= 0) {
      const entry = suggestions[activeIndex];
      if (entry) {
        event.preventDefault();
        select(entry);
      }
      return;
    }

    if (event.key === "Escape" && showList) {
      event.preventDefault();
      event.stopPropagation();
      setOpen(false);
      setActiveIndex(-1);
    }
  }

  return (
    <div
      className="exercise-combobox"
      ref={wrapperRef}
      onBlur={(event) => {
        const next = event.relatedTarget;
        if (!(next instanceof Node) || !wrapperRef.current?.contains(next)) {
          setOpen(false);
          setActiveIndex(-1);
        }
      }}
    >
      <input
        id={id}
        className="input"
        role="combobox"
        aria-expanded={showList}
        aria-controls={`${id}-listbox`}
        aria-autocomplete="list"
        aria-activedescendant={activeId}
        aria-haspopup="listbox"
        autoComplete="off"
        spellCheck={false}
        value={value}
        maxLength={120}
        placeholder={placeholder}
        onChange={(event) => handleChange(event.target.value)}
        onFocus={() => setOpen(true)}
        onKeyDown={handleKeyDown}
      />

      {showList && (
        <div
          className="exercise-suggestions"
          id={`${id}-listbox`}
          role="listbox"
          aria-label={t("workouts.catalogSuggestions")}
        >
          {suggestions.length === 0 ? (
            <p className="exercise-suggestion-empty" role="status">
              {t("workouts.catalogNoMatch")}
            </p>
          ) : (
            suggestions.map((entry, index) => {
              const display = exerciseDisplayName(entry, lang);
              const secondary = lang === "pt-BR" ? entry.names.en : entry.names["pt-BR"];
              return (
                <button
                  type="button"
                  key={entry.id}
                  id={`${id}-option-${index}`}
                  role="option"
                  aria-selected={index === activeIndex}
                  className="exercise-suggestion"
                  tabIndex={-1}
                  onMouseDown={(event) => event.preventDefault()}
                  onClick={() => select(entry)}
                  onMouseEnter={() => setActiveIndex(index)}
                >
                  <span className="exercise-suggestion-name">{display}</span>
                  <span className="exercise-suggestion-meta">
                    {secondary} · {t(exerciseEquipmentKey(entry.equipment))}
                  </span>
                </button>
              );
            })
          )}
        </div>
      )}
    </div>
  );
}
