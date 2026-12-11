package workout

import (
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"github.com/diegobraga92/pudimproductivity/backend/internal/contexts/audit"
	"github.com/diegobraga92/pudimproductivity/backend/internal/platform/eventbus"
)

// RegisterWorkoutRoutes wires the workout REST endpoints.
func RegisterWorkoutRoutes(r chi.Router, repo Repository, auditLogger audit.Logger, bus eventbus.Bus) {
	service := NewService(repo, auditLogger, bus)
	handler := NewHandler(service)
	catalogHandler := NewCatalogHandler()

	r.Route("/api/v1/workouts", func(r chi.Router) {
		r.Get("/", handler.ListRoutines)
		r.Post("/", handler.CreateRoutine)

		// Static route before the {routineId} subrouter; otherwise "catalog"
		// would be interpreted as a routine ID.
		r.Get("/catalog", catalogHandler.List)

		r.Route("/{routineId}", func(r chi.Router) {
			r.Get("/", handler.GetRoutine)
			r.Put("/", handler.UpdateRoutine)
			r.Delete("/", handler.DeleteRoutine)

			r.Route("/exercises", func(r chi.Router) {
				r.Get("/", handler.ListExercises)
				r.Post("/", handler.CreateExercise)
				r.Route("/{exerciseId}", func(r chi.Router) {
					r.Put("/", handler.UpdateExercise)
					r.Delete("/", handler.DeleteExercise)
				})
			})
		})
	})

	log.Info().Msg("workout module routes registered")
}
