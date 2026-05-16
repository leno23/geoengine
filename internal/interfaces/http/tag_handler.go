package http

import (
	"encoding/json"
	"net/http"
)

type TagRequest struct {
	Tags []string `json:"tags"`
}

func (h *EntityHandler) AddTags(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		HandleBadRequest(w, "id required")
		return
	}

	var req TagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	if err := h.service.AddTags(r.Context(), id, req.Tags); err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *EntityHandler) RemoveTags(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req TagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	if err := h.service.RemoveTags(r.Context(), id, req.Tags); err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
