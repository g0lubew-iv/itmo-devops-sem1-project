package csvdata

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"
)

func TestWriteCSV(t *testing.T) {
	prices := []Price{
		{
			ID:         1,
			Name:       "Milk",
			Category:   "Dairy",
			Price:      "99.90",
			CreateDate: time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC),
		},
	}

	data, err := Write(prices)
	if err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	reader := csv.NewReader(strings.NewReader(string(data)))

	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("failed to read generated CSV: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

	expectedHeader := []string{
		"id", "name", "category", "price", "create_date",
	}

	for i, value := range expectedHeader {
		if records[0][i] != value {
			t.Errorf("unexpected header column %d: got %q, want %q",
				i, records[0][i], value)
		}
	}

	expectedRecord := []string{
		"1", "Milk", "Dairy", "99.90", "2026-12-14",
	}

	for i, value := range expectedRecord {
		if records[1][i] != value {
			t.Errorf("unexpected value in column %d: got %q, want %q",
				i, records[1][i], value)
		}
	}
}
