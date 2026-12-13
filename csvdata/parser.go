package csvdata

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Price struct {
	ID         int64
	Name       string
	Category   string
	Price      string
	CreateDate time.Time
}

type ParseStats struct {
	TotalCount   int
	ValidCount   int
	InvalidCount int
}

var pricePattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

var requiredColumns = []string{
	"id",
	"name",
	"category",
	"price",
}

func Parse(data []byte) ([]Price, ParseStats, error) {
	var stats ParseStats

	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, stats, fmt.Errorf("read CSV header: %w", err)
	}

	columns := make(map[string]int)

	for i, column := range header {
		name := strings.TrimSpace(strings.TrimPrefix(column, "\uFEFF"))
		name = strings.ToLower(name)

		if _, exists := columns[name]; exists {
			return nil, stats, fmt.Errorf("duplicate CSV column: %s", name)
		}

		columns[name] = i
	}

	for _, column := range requiredColumns {
		if _, exists := columns[column]; !exists {
			return nil, stats, fmt.Errorf("missing required CSV column: %s", column)
		}
	}

	dateColumn, exists := columns["create_date"]
	if !exists {
		dateColumn, exists = columns["date"]
	}
	if !exists {
		return nil, stats, fmt.Errorf("missing required CSV column: create_date or date")
	}

	var prices []Price

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}

		stats.TotalCount++

		if err != nil {
			stats.InvalidCount++
			continue
		}

		if len(record) != len(header) {
			stats.InvalidCount++
			continue
		}

		price, err := parseRecord(record, columns, dateColumn)
		if err != nil {
			stats.InvalidCount++
			continue
		}

		prices = append(prices, price)
		stats.ValidCount++
	}

	return prices, stats, nil
}

func parseRecord(
	record []string,
	columns map[string]int,
	dateColumn int,
) (Price, error) {
	var result Price

	id, err := strconv.ParseInt(
		strings.TrimSpace(record[columns["id"]]),
		10,
		64,
	)
	if err != nil || id <= 0 {
		return result, fmt.Errorf("invalid ID")
	}

	name := strings.TrimSpace(record[columns["name"]])
	category := strings.TrimSpace(record[columns["category"]])
	price := strings.TrimSpace(record[columns["price"]])
	date := strings.TrimSpace(record[dateColumn])

	if name == "" || category == "" {
		return result, fmt.Errorf("empty name or category")
	}

	if !pricePattern.MatchString(price) {
		return result, fmt.Errorf("invalid price format")
	}

	if priceValue, err := strconv.ParseFloat(price, 64); err != nil || priceValue <= 0 {
		return result, fmt.Errorf("price must be positive")
	}

	// pg NUMERIC(14, 2) allows at most 12 integer digits
	integerPart := strings.Split(price, ".")[0]
	if len(strings.TrimLeft(integerPart, "0")) > 12 {
		return result, fmt.Errorf("price exceeds maximum value")
	}

	createDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return result, fmt.Errorf("invalid date")
	}

	result = Price{
		ID:         id,
		Name:       name,
		Category:   category,
		Price:      price,
		CreateDate: createDate,
	}

	return result, nil
}
