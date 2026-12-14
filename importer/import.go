package importer

import (
	"database/sql"
	"errors"
	"fmt"

	"project_sem/archive"
	"project_sem/csvdata"
	"project_sem/database"
)

var (
	ErrInvalidArchive = errors.New("invalid archive")
	ErrInvalidCSV     = errors.New("invalid CSV")
)

type Result struct {
	TotalCount      int    `json:"total_count"`
	DuplicatesCount int    `json:"duplicates_count"`
	TotalItems      int    `json:"total_items"`
	TotalCategories int    `json:"total_categories"`
	TotalPrice      string `json:"total_price"`
}

// Import extracts, validates and imports prices from archive
func Import(db *sql.DB, archiveData []byte, archiveType string) (Result, error) {
	var result Result

	csvContent, err := archive.Extract(archiveData, archiveType)
	if err != nil {
		return result, fmt.Errorf("%w: %w", ErrInvalidArchive, err)
	}

	prices, parseStats, err := csvdata.Parse(csvContent)
	if err != nil {
		return result, fmt.Errorf("%w: %w", ErrInvalidCSV, err)
	}

	result.TotalCount = parseStats.TotalCount

	uniquePrices, archiveDuplicates := removeDuplicates(prices)

	insertStats, err := database.InsertPrices(db, uniquePrices)
	if err != nil {
		return result, fmt.Errorf("insert prices: %w", err)
	}

	result.DuplicatesCount = archiveDuplicates + insertStats.DuplicatesCount

	totals, err := database.GetTotals(db)
	if err != nil {
		return result, fmt.Errorf("get totals: %w", err)
	}

	result.TotalItems = totals.TotalItems
	result.TotalCategories = totals.TotalCategories
	result.TotalPrice = totals.TotalPrice

	return result, nil
}

func removeDuplicates(prices []csvdata.Price) ([]csvdata.Price, int) {
	seen := make(map[int64]struct{}, len(prices))
	unique := make([]csvdata.Price, 0, len(prices))
	duplicates := 0

	for _, price := range prices {
		if _, exists := seen[price.ID]; exists {
			duplicates++
			continue
		}

		seen[price.ID] = struct{}{}
		unique = append(unique, price)
	}

	return unique, duplicates
}
