package http

import (
	"encoding/json"
	"net/http"
)

type BulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

func (h *EntityHandler) BulkDelete(w http.ResponseWriter, r *http.Request) {
	var req BulkDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	deleted := 0
	failed := 0
	for _, id := range req.IDs {
		if err := h.service.Delete(r.Context(), id); err != nil {
			failed++
		} else {
			deleted++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"deleted": deleted,
		"failed":  failed,
		"total":   len(req.IDs),
	})
}
