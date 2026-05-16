package http

import (
	"encoding/json"
	"net/http"
)

type RenameRequest struct {
	ID      string `json:"id"`
	NewName string `json:"new_name"`
}

func (h *EntityHandler) Rename(w http.ResponseWriter, r *http.Request) {
	var req RenameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	if err := h.service.Rename(r.Context(), req.ID, req.NewName); err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
