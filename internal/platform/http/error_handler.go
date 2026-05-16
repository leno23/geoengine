package http

import (
	"encoding/json"
	"net/http"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func HandleError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIError{Code: http.StatusText(code), Message: message})
}

func HandleNotFound(w http.ResponseWriter, resource string) {
	HandleError(w, http.StatusNotFound, resource+" not found")
}

func HandleBadRequest(w http.ResponseWriter, message string) {
	HandleError(w, http.StatusBadRequest, message)
}

func HandleInternalError(w http.ResponseWriter, message string) {
	HandleError(w, http.StatusInternalServerError, message)
}
