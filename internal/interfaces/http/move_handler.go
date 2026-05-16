package http

import (
	"encoding/json"
	"net/http"
)

type MoveRequest struct {
	ID      string  `json:"id"`
	NewLat  float64 `json:"new_lat"`
	NewLon  float64 `json:"new_lon"`
}

func (h *EntityHandler) Move(w http.ResponseWriter, r *http.Request) {
	var req MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	if err := h.service.Move(r.Context(), req.ID, req.NewLat, req.NewLon); err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
