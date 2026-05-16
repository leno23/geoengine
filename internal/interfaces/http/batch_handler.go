package http

import (
	"encoding/json"
	"net/http"
)

type BatchRequest struct {
	Entities []EntityPayload `json:"entities"`
}

func (h *EntityHandler) BatchCreate(w http.ResponseWriter, r *http.Request) {
	var req BatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	results := make([]string, 0, len(req.Entities))
	for _, e := range req.Entities {
		id, err := h.service.Create(r.Context(), &e)
		if err != nil {
			HandleError(w, err, http.StatusInternalServerError)
			return
		}
		results = append(results, id)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ids":    results,
		"count":  len(results),
	})
}
