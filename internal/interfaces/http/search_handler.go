package http

import (
	"encoding/json"
	"net/http"
	"strings"
)

type SearchRequest struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

func (h *EntityHandler) Search(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	if req.Limit <= 0 {
		req.Limit = 20
	}

	entities, err := h.service.List(r.Context())
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	results := make([]interface{}, 0)
	query := strings.ToLower(req.Query)
	for _, e := range entities {
		if strings.Contains(strings.ToLower(e.Name), query) ||
			strings.Contains(strings.ToLower(e.Description), query) {
			results = append(results, e)
			if len(results) >= req.Limit {
				break
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
