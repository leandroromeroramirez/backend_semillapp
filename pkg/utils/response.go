package utils

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse representa una respuesta de error en formato JSON
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// RespondJSON envía una respuesta JSON con el status code especificado
func RespondJSON(w http.ResponseWriter, status int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(response)
}

// RespondError envía una respuesta de error estandarizada
func RespondError(w http.ResponseWriter, status int, errMessage string) {
	RespondJSON(w, status, ErrorResponse{Error: errMessage})
}
