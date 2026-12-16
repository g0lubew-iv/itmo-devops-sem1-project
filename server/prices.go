package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"project_sem/archive"
	"project_sem/csvdata"
	"project_sem/database"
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

		var archiveData []byte

		if strings.HasPrefix(
			strings.ToLower(r.Header.Get("Content-Type")),
			"multipart/form-data",
		) {
			file, _, err := r.FormFile("file")
			if err != nil {
				var maxBytesError *http.MaxBytesError
				if errors.As(err, &maxBytesError) {
					writeError(w, http.StatusRequestEntityTooLarge, "archive is too large")
					return
				}

				writeError(w, http.StatusBadRequest, "missing or invalid file field")
				return
			}
			defer file.Close()

			if r.MultipartForm != nil {
				defer r.MultipartForm.RemoveAll()
			}

			archiveData, err = io.ReadAll(file)
			if err != nil {
				var maxBytesError *http.MaxBytesError
				if errors.As(err, &maxBytesError) {
					writeError(w, http.StatusRequestEntityTooLarge, "archive is too large")
					return
				}

				writeError(w, http.StatusBadRequest, "failed to read uploaded file")
				return
			}
		} else {
			var err error
			archiveData, err = io.ReadAll(r.Body)
			if err != nil {
				var maxBytesError *http.MaxBytesError
				if errors.As(err, &maxBytesError) {
					writeError(w, http.StatusRequestEntityTooLarge, "archive is too large")
					return
				}

				writeError(w, http.StatusBadRequest, "failed to read request body")
				return
			}
		}

		result, err := importer.Import(db, archiveData, archiveType)
		if err != nil {
			if errors.Is(err, importer.ErrInvalidArchive) ||
				errors.Is(err, importer.ErrInvalidCSV) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		writeJSON(w, http.StatusOK, result)
	}
}

func exportPricesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter, err := parsePriceFilter(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		prices, err := database.GetPrices(db, filter)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to get prices")
			return
		}

		csvData, err := csvdata.Write(prices)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to generate CSV")
			return
		}

		zipData, err := archive.CreateZIP(csvData)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create ZIP archive")
			return
		}

		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="prices.zip"`)
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(zipData)))
		w.WriteHeader(http.StatusOK)

		_, _ = w.Write(zipData)
	}
}

func parsePriceFilter(r *http.Request) (database.PriceFilter, error) {
	var filter database.PriceFilter

	query := r.URL.Query()

	if value := query.Get("start"); value != "" {
		date, err := time.Parse("2006-01-02", value)
		if err != nil {
			return filter, fmt.Errorf("invalid start date: expected YYYY-MM-DD")
		}
		filter.StartDate = &date
	}

	if value := query.Get("end"); value != "" {
		date, err := time.Parse("2006-01-02", value)
		if err != nil {
			return filter, fmt.Errorf("invalid end date: expected YYYY-MM-DD")
		}
		filter.EndDate = &date
	}

	if filter.StartDate != nil && filter.EndDate != nil &&
		filter.StartDate.After(*filter.EndDate) {
		return filter, fmt.Errorf("start date must not be after end date")
	}

	if value := query.Get("min"); value != "" {
		if err := validatePrice(value); err != nil {
			return filter, fmt.Errorf("invalid min price")
		}
		filter.MinPrice = &value
	}

	if value := query.Get("max"); value != "" {
		if err := validatePrice(value); err != nil {
			return filter, fmt.Errorf("invalid max price")
		}
		filter.MaxPrice = &value
	}

	if filter.MinPrice != nil && filter.MaxPrice != nil {
		min, _ := parseDecimal(*filter.MinPrice)
		max, _ := parseDecimal(*filter.MaxPrice)

		if min > max {
			return filter, fmt.Errorf("min price must not be greater than max price")
		}
	}

	return filter, nil
}

func validatePrice(value string) error {
	if value == "" {
		return fmt.Errorf("empty price")
	}

	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return fmt.Errorf("invalid price")
	}

	if len(parts) == 2 && (len(parts[1]) == 0 || len(parts[1]) > 2) {
		return fmt.Errorf("invalid decimal places")
	}

	for _, part := range parts {
		for _, char := range part {
			if char < '0' || char > '9' {
				return fmt.Errorf("price must contain only digits")
			}
		}
	}

	price, err := parseDecimal(value)
	if err != nil || price < 0 {
		return fmt.Errorf("price must not be negative")
	}

	return nil
}

func parseDecimal(value string) (float64, error) {
	var result float64
	_, err := fmt.Sscanf(value, "%f", &result)
	return result, err
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
