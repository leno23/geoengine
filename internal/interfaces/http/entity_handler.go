package http

import (
	"encoding/json"
	"net/http"

	"github.com/yourcompany/geoengine/internal/domain"
)

type EntityHandler struct {
	service SpatialService
}

func NewEntityHandler(service SpatialService) *EntityHandler {
	return &EntityHandler{service: service}
}

func (h *EntityHandler) Persist(w http.ResponseWriter, r *http.Request) {
	var entity domain.SpatialEntity
	if err := json.NewDecoder(r.Body).Decode(&entity); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := entity.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.service.Persist(r.Context(), &entity); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": entity.ID})
}

func (h *EntityHandler) Retrieve(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	entity, err := h.service.Retrieve(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entity)
}

func (h *EntityHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.Delete(r.Context(), id); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
