package workout

import (
	"net/http"

	"github.com/rs/zerolog/log"

	httpx "github.com/diegobraga92/pudimproductivity/backend/internal/platform/http"
)

// CatalogHandler serves the bundled, read-only exercise catalog.
type CatalogHandler struct {
	entries []ExerciseCatalogEntry
	err     error
}

// NewCatalogHandler loads the embedded catalog; a failure is surfaced by the
// handler as a 500 instead of preventing the workout module from starting.
func NewCatalogHandler() *CatalogHandler {
	entries, err := LoadExerciseCatalog()
	if err != nil {
		log.Error().Err(err).Msg("load exercise catalog failed")
	}
	return &CatalogHandler{entries: entries, err: err}
}

func (h *CatalogHandler) List(w http.ResponseWriter, _ *http.Request) {
	if h.err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load exercise catalog")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, h.entries)
}
