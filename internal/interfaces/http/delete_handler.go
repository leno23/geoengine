package http

import (
	"net/http"
)

func (h *EntityHandler) DeleteEntity(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		HandleBadRequest(w, "id required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		HandleNotFound(w, "entity")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
