package http

import (
	"encoding/json"
	"net/http"
)

type BatchUpdateRequest struct {
	IDs    []string               `json:"ids"`
	Updates map[string]interface{} `json:"updates"`
}

func (h *EntityHandler) BatchUpdate(w http.ResponseWriter, r *http.Request) {
	var req BatchUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	updated := 0
	failed := 0
	for _, id := range req.IDs {
		if err := h.service.UpdateFields(r.Context(), id, req.Updates); err != nil {
			failed++
		} else {
			updated++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"updated": updated,
		"failed":  failed,
	})
}
