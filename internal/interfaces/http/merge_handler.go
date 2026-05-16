package http

import (
	"encoding/json"
	"net/http"
)

type MergeRequest struct {
	SourceID string `json:"source_id"`
	TargetID string `json:"target_id"`
}

func (h *EntityHandler) Merge(w http.ResponseWriter, r *http.Request) {
	var req MergeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	if err := h.service.Merge(r.Context(), req.SourceID, req.TargetID); err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
