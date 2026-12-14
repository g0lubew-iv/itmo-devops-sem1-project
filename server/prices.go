package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"project_sem/importer"
)

const maxArchiveSize = 110 << 20 // 110 MB

type errorResponse struct {
	Error string `json:"error"`
}

func importPricesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		archiveType := strings.ToLower(r.URL.Query().Get("type"))
		if archiveType == "" {
			archiveType = "zip"
		}

		if archiveType != "zip" && archiveType != "tar" {
			writeError(w, http.StatusBadRequest, "unsupported archive type")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxArchiveSize)

		archiveData, err := io.ReadAll(r.Body)
		if err != nil {
			var maxBytesError *http.MaxBytesError

			if errors.As(err, &maxBytesError) {
				writeError(
					w,
					http.StatusRequestEntityTooLarge,
					"archive is too large",
				)
				return
			}

			writeError(
				w,
				http.StatusBadRequest,
				"failed to read request body",
			)
			return
		}

		result, err := importer.Import(db, archiveData, archiveType)
		if err != nil {
			if errors.Is(err, importer.ErrInvalidArchive) ||
				errors.Is(err, importer.ErrInvalidCSV) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeError(
				w,
				http.StatusInternalServerError,
				"internal server error",
			)
			return
		}

		writeJSON(w, http.StatusOK, result)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{
		Error: message,
	})
}
