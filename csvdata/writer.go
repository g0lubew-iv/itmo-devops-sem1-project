package csvdata

import (
	"bytes"
	"encoding/csv"
	"fmt"
)

func Write(prices []Price) ([]byte, error) {
	var buffer bytes.Buffer

	writer := csv.NewWriter(&buffer)

	header := []string{
		"id",
		"name",
		"category",
		"price",
		"create_date",
	}

	if err := writer.Write(header); err != nil {
		return nil, fmt.Errorf("write CSV header: %w", err)
	}

	for _, price := range prices {
		record := []string{
			fmt.Sprintf("%d", price.ID),
			price.Name,
			price.Category,
			price.Price,
			price.CreateDate.Format("2006-01-02"),
		}

		if err := writer.Write(record); err != nil {
			return nil, fmt.Errorf("write CSV record: %w", err)
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("flush CSV: %w", err)
	}

	return buffer.Bytes(), nil
}
