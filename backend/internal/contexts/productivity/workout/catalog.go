package workout

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// The catalog is generated offline from a free-exercise-db snapshot and
// committed with the source attribution in catalog/README.md. It is embedded so
// exercise suggestions work without an external API at runtime.
//
//go:embed catalog/catalog.json
var exerciseCatalogJSON []byte

// CatalogNames is the localized display name of a catalog exercise.
type CatalogNames struct {
	EN   string `json:"en"`
	PTBR string `json:"pt-BR"`
}

// ExerciseCatalogEntry is one suggestion returned by the catalog endpoint.
type ExerciseCatalogEntry struct {
	ID              string       `json:"id"`
	Names           CatalogNames `json:"names"`
	Aliases         []string     `json:"aliases"`
	Category        string       `json:"category"`
	Equipment       string       `json:"equipment"`
	MovementPattern string       `json:"movement_pattern"`
	PrimaryMuscles  []string     `json:"primary_muscles"`
}

// catalogFileEntry includes the upstream ID that is useful when refreshing the
// snapshot but is not part of the public API contract.
type catalogFileEntry struct {
	ID              string       `json:"id"`
	SourceID        string       `json:"source_id"`
	Names           CatalogNames `json:"names"`
	Aliases         []string     `json:"aliases"`
	Category        string       `json:"category"`
	Equipment       string       `json:"equipment"`
	MovementPattern string       `json:"movement_pattern"`
	PrimaryMuscles  []string     `json:"primary_muscles"`
}

var (
	catalogOnce    sync.Once
	catalogEntries []ExerciseCatalogEntry
	catalogErr     error
)

var allowedCatalogEquipment = map[string]struct{}{
	"barbell":    {},
	"bodyweight": {},
	"cable":      {},
	"dumbbell":   {},
	"ez-bar":     {},
	"kettlebell": {},
	"machine":    {},
	"other":      {},
}

var allowedCatalogPatterns = map[string]struct{}{
	"bridge":    {},
	"calf":      {},
	"cardio":    {},
	"carry":     {},
	"core":      {},
	"curl":      {},
	"extension": {},
	"fly":       {},
	"hinge":     {},
	"lunge":     {},
	"other":     {},
	"press":     {},
	"pulldown":  {},
	"pullup":    {},
	"raise":     {},
	"row":       {},
	"shrug":     {},
	"squat":     {},
}

// LoadExerciseCatalog parses and validates the embedded catalog exactly once.
func LoadExerciseCatalog() ([]ExerciseCatalogEntry, error) {
	catalogOnce.Do(func() {
		var parsed []catalogFileEntry
		if err := json.Unmarshal(exerciseCatalogJSON, &parsed); err != nil {
			catalogErr = fmt.Errorf("parse exercise catalog: %w", err)
			return
		}
		if err := validateExerciseCatalog(parsed); err != nil {
			catalogErr = fmt.Errorf("validate exercise catalog: %w", err)
			return
		}

		catalogEntries = make([]ExerciseCatalogEntry, 0, len(parsed))
		for _, entry := range parsed {
			catalogEntries = append(catalogEntries, ExerciseCatalogEntry{
				ID:              entry.ID,
				Names:           entry.Names,
				Aliases:         entry.Aliases,
				Category:        entry.Category,
				Equipment:       entry.Equipment,
				MovementPattern: entry.MovementPattern,
				PrimaryMuscles:  entry.PrimaryMuscles,
			})
		}
	})
	if catalogErr != nil {
		return nil, catalogErr
	}
	return catalogEntries, nil
}

func validateExerciseCatalog(entries []catalogFileEntry) error {
	if len(entries) == 0 {
		return errors.New("catalog is empty")
	}

	seenIDs := make(map[string]struct{}, len(entries))
	for index, entry := range entries {
		label := fmt.Sprintf("entry %d", index+1)
		if strings.TrimSpace(entry.ID) == "" {
			return fmt.Errorf("%s: id is required", label)
		}
		if _, exists := seenIDs[entry.ID]; exists {
			return fmt.Errorf("%s: duplicate id %q", label, entry.ID)
		}
		seenIDs[entry.ID] = struct{}{}

		if strings.TrimSpace(entry.SourceID) == "" {
			return fmt.Errorf("%s: source id is required", label)
		}
		if strings.TrimSpace(entry.Names.EN) == "" {
			return fmt.Errorf("%s: English name is required", label)
		}
		if strings.TrimSpace(entry.Names.PTBR) == "" {
			return fmt.Errorf("%s: Portuguese name is required", label)
		}
		if strings.TrimSpace(entry.Category) == "" {
			return fmt.Errorf("%s: category is required", label)
		}
		if _, ok := allowedCatalogEquipment[entry.Equipment]; !ok {
			return fmt.Errorf("%s: unknown equipment %q", label, entry.Equipment)
		}
		if _, ok := allowedCatalogPatterns[entry.MovementPattern]; !ok {
			return fmt.Errorf("%s: unknown movement pattern %q", label, entry.MovementPattern)
		}
		if len(entry.PrimaryMuscles) == 0 {
			return fmt.Errorf("%s: at least one primary muscle is required", label)
		}
		for _, alias := range entry.Aliases {
			if strings.TrimSpace(alias) == "" {
				return fmt.Errorf("%s: aliases cannot be blank", label)
			}
		}
	}
	return nil
}
