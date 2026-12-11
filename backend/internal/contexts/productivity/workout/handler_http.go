package workout

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	httpx "github.com/diegobraga92/pudimproductivity/backend/internal/platform/http"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListRoutines(w http.ResponseWriter, r *http.Request) {
	routines, err := h.service.List(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("list workout routines failed")
		httpx.WriteError(w, http.StatusInternalServerError, "failed to list workout routines")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toRoutineResponses(routines))
}

func (h *Handler) CreateRoutine(w http.ResponseWriter, r *http.Request) {
	var req RoutineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	routine, err := h.service.Create(r.Context(), req.toInput())
	if err != nil {
		log.Error().Err(err).Msg("create workout routine failed")
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toRoutineResponse(routine))
}

func (h *Handler) GetRoutine(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "routineId")
	routine, err := h.service.Get(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "workout routine not found")
		return
	}
	if err != nil {
		log.Error().Err(err).Str("routine_id", id).Msg("get workout routine failed")
		httpx.WriteError(w, http.StatusInternalServerError, "failed to get workout routine")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toRoutineResponse(routine))
}

func (h *Handler) UpdateRoutine(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "routineId")
	var req RoutineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	routine, err := h.service.Update(r.Context(), id, req.toInput())
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "workout routine not found")
		return
	}
	if err != nil {
		log.Error().Err(err).Str("routine_id", id).Msg("update workout routine failed")
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toRoutineResponse(routine))
}

func (h *Handler) DeleteRoutine(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "routineId")
	err := h.service.Delete(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "workout routine not found")
		return
	}
	if err != nil {
		log.Error().Err(err).Str("routine_id", id).Msg("delete workout routine failed")
		httpx.WriteError(w, http.StatusInternalServerError, "failed to delete workout routine")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListExercises(w http.ResponseWriter, r *http.Request) {
	routineID := chi.URLParam(r, "routineId")
	routine, err := h.service.Get(r.Context(), routineID)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "workout routine not found")
		return
	}
	if err != nil {
		log.Error().Err(err).Str("routine_id", routineID).Msg("list workout exercises failed")
		httpx.WriteError(w, http.StatusInternalServerError, "failed to list workout exercises")
		return
	}

	exercises := make([]ExerciseResponse, 0, len(routine.Exercises))
	for _, exercise := range routine.Exercises {
		exercises = append(exercises, toExerciseResponse(exercise))
	}
	httpx.WriteJSON(w, http.StatusOK, exercises)
}

func (h *Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	routineID := chi.URLParam(r, "routineId")
	var req ExerciseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	exercise, err := h.service.CreateExercise(r.Context(), routineID, req.toInput())
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "workout routine not found")
		return
	}
	if err != nil {
		log.Error().Err(err).Str("routine_id", routineID).Msg("create workout exercise failed")
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toExerciseResponse(exercise))
}

func (h *Handler) UpdateExercise(w http.ResponseWriter, r *http.Request) {
	routineID := chi.URLParam(r, "routineId")
	exerciseID := chi.URLParam(r, "exerciseId")
	var req ExerciseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	exercise, err := h.service.UpdateExercise(r.Context(), routineID, exerciseID, req.toInput())
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "workout exercise not found")
		return
	}
	if err != nil {
		log.Error().Err(err).Str("routine_id", routineID).Str("exercise_id", exerciseID).Msg("update workout exercise failed")
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toExerciseResponse(exercise))
}

func (h *Handler) DeleteExercise(w http.ResponseWriter, r *http.Request) {
	routineID := chi.URLParam(r, "routineId")
	exerciseID := chi.URLParam(r, "exerciseId")
	err := h.service.DeleteExercise(r.Context(), routineID, exerciseID)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "workout exercise not found")
		return
	}
	if err != nil {
		log.Error().Err(err).Str("routine_id", routineID).Str("exercise_id", exerciseID).Msg("delete workout exercise failed")
		httpx.WriteError(w, http.StatusInternalServerError, "failed to delete workout exercise")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
