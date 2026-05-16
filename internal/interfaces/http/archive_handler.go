package http

import (
	"encoding/json"
	"net/http"
)

func (h *EntityHandler) Archive(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		HandleBadRequest(w, "id required")
		return
	}

	if err := h.service.Archive(r.Context(), id); err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *EntityHandler) Restore(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.Restore(r.Context(), id); err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *EntityHandler) ListArchived(w http.ResponseWriter, r *http.Request) {
	entities, err := h.service.ListArchived(r.Context())
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entities)
}
