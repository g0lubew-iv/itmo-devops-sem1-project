package importer

import (
	"testing"
	"time"

	"project_sem/csvdata"
)

func TestRemoveDuplicates(t *testing.T) {
	date := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)

	prices := []csvdata.Price{
		{
			ID:         1,
			Name:       "Milk",
			Category:   "Dairy",
			Price:      "100.00",
			CreateDate: date,
		},
		{
			ID:         2,
			Name:       "Bread",
			Category:   "Bakery",
			Price:      "50.00",
			CreateDate: date,
		},
		{
			ID:         1,
			Name:       "Another milk",
			Category:   "Dairy",
			Price:      "120.00",
			CreateDate: date,
		},
	}

	unique, duplicates := removeDuplicates(prices)

	if len(unique) != 2 {
		t.Errorf("expected 2 unique prices, got %d", len(unique))
	}

	if duplicates != 1 {
		t.Errorf("expected 1 duplicate, got %d", duplicates)
	}

	if unique[0].Name != "Milk" {
		t.Errorf("expected first record to be preserved, got %s", unique[0].Name)
	}
}
