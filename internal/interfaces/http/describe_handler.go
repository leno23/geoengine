package http

import (
	"encoding/json"
	"net/http"
)

func (h *EntityHandler) Describe(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		HandleBadRequest(w, "id required")
		return
	}

	entity, err := h.service.Get(r.Context(), id)
	if err != nil {
		HandleNotFound(w, "entity")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entity)
}
