package http

import (
	"encoding/json"
	"net/http"
)

type WebhookSubscription struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Events []string `json:"events"`
}

type WebhookHandler struct {
	subscriptions map[string]*WebhookSubscription
}

func NewWebhookHandler() *WebhookHandler {
	return &WebhookHandler{
		subscriptions: make(map[string]*WebhookSubscription),
	}
}

func (h *WebhookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var sub WebhookSubscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}
	h.subscriptions[sub.ID] = &sub
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

func (h *WebhookHandler) List(w http.ResponseWriter, r *http.Request) {
	subs := make([]*WebhookSubscription, 0, len(h.subscriptions))
	for _, s := range h.subscriptions {
		subs = append(subs, s)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}
