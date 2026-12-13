package server

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

func New() *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/health", healthHandler).
		Methods(http.MethodGet)

	return router
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	}); err != nil {
		return
	}
}
