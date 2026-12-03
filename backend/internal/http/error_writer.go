package http

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
	})
}

func SessionErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("session error: %v", err)
	writeError(w, "internal server error", http.StatusInternalServerError)
}
