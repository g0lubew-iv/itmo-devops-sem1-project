package server

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

func New(db *sql.DB) *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/health", healthHandler).
		Methods(http.MethodGet)

	router.HandleFunc("/api/v0/prices", importPricesHandler(db)).
		Methods(http.MethodPost)

	router.HandleFunc("/api/v0/prices", exportPricesHandler(db)).
		Methods(http.MethodGet)

	return router
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
