package csvdata

import (
	"os"
	"testing"
)

func TestParseSampleCSV(t *testing.T) {
	data, err := os.ReadFile("../sample_data/data.csv")
	if err != nil {
		t.Fatal(err)
	}

	prices, stats, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	if stats.TotalCount == 0 {
		t.Fatal("expected CSV records")
	}

	if stats.ValidCount != len(prices) {
		t.Fatalf(
			"valid count %d does not match parsed records %d",
			stats.ValidCount,
			len(prices),
		)
	}

	t.Logf("Total: %d, valid: %d, invalid: %d",
		stats.TotalCount,
		stats.ValidCount,
		stats.InvalidCount,
	)
}

func TestParseDifferentColumnOrder(t *testing.T) {
	data := []byte(
		"price,create_date,id,category,name\n" +
			"799.99,2024-01-01,1,Electronics,iPhone 13\n",
	)

	prices, stats, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(prices) != 1 || stats.ValidCount != 1 {
		t.Fatalf("unexpected result: %+v", stats)
	}

	if prices[0].ID != 1 {
		t.Fatalf("expected ID 1, got %d", prices[0].ID)
	}
}

func TestParseInvalidRows(t *testing.T) {
	data := []byte(
		"id,name,category,price,create_date\n" +
			"1,iPhone,Electronics,799.99,2024-01-01\n" +
			"2,,Electronics,100,2024-01-01\n" +
			"3,Book,Books,-10,2024-01-01\n",
	)

	prices, stats, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(prices) != 1 {
		t.Fatalf("expected 1 valid row, got %d", len(prices))
	}

	if stats.InvalidCount != 2 {
		t.Fatalf("expected 2 invalid rows, got %d", stats.InvalidCount)
	}
}

func TestParseMissingColumn(t *testing.T) {
	data := []byte(
		"id,name,category,price\n" +
			"1,iPhone,Electronics,799.99\n",
	)

	_, _, err := Parse(data)
	if err == nil {
		t.Fatal("expected error for missing date column")
	}
}
