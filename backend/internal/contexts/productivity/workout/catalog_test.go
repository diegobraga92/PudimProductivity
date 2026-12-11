package workout

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestExerciseCatalogLoadsCuratedEntries(t *testing.T) {
	entries, err := LoadExerciseCatalog()
	if err != nil {
		t.Fatalf("LoadExerciseCatalog: %v", err)
	}
	if len(entries) < 100 {
		t.Fatalf("catalog has %d entries, want at least 100", len(entries))
	}

	for _, entry := range entries {
		if entry.ID == "" || entry.Names.EN == "" || entry.Names.PTBR == "" {
			t.Fatalf("entry is missing identity fields: %+v", entry)
		}
		if entry.Equipment == "" || entry.MovementPattern == "" || len(entry.PrimaryMuscles) == 0 {
			t.Fatalf("entry is missing catalog metadata: %+v", entry)
		}
	}
}

func TestValidateExerciseCatalogRejectsDuplicateIDs(t *testing.T) {
	entry := catalogFileEntry{
		ID:              "barbell-curl",
		SourceID:        "Barbell_Curl",
		Names:           CatalogNames{EN: "Barbell Curl", PTBR: "Rosca com barra"},
		Category:        "strength",
		Equipment:       "barbell",
		MovementPattern: "curl",
		PrimaryMuscles:  []string{"biceps"},
	}

	err := validateExerciseCatalog([]catalogFileEntry{entry, entry})
	if err == nil || !strings.Contains(err.Error(), "duplicate id") {
		t.Fatalf("err = %v, want duplicate id error", err)
	}
}

func TestWorkoutCatalogRouteIsNotTreatedAsRoutineID(t *testing.T) {
	router := chi.NewRouter()
	RegisterWorkoutRoutes(router, &fakeWorkoutRepo{getErr: ErrNotFound}, nil, nil)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/workouts/catalog", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", recorder.Code, recorder.Body.String())
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("content type = %q, want application/json", contentType)
	}

	var entries []ExerciseCatalogEntry
	if err := json.NewDecoder(recorder.Body).Decode(&entries); err != nil {
		t.Fatalf("decode catalog response: %v", err)
	}
	if len(entries) < 100 {
		t.Fatalf("catalog route returned %d entries, want at least 100", len(entries))
	}
}

func TestCatalogHandlerReturns500WhenCatalogIsUnavailable(t *testing.T) {
	handler := &CatalogHandler{err: errors.New("broken catalog")}
	recorder := httptest.NewRecorder()

	handler.List(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/workouts/catalog", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "failed to load exercise catalog") {
		t.Fatalf("body = %s, want catalog failure message", recorder.Body.String())
	}
}
