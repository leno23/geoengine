package http

import (
	"encoding/json"
	"net/http"
)

type CloneRequest struct {
	SourceID string `json:"source_id"`
	NewName  string `json:"new_name"`
}

func (h *EntityHandler) Clone(w http.ResponseWriter, r *http.Request) {
	var req CloneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	cloned, err := h.service.Clone(r.Context(), req.SourceID, req.NewName)
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cloned)
}
