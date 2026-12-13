package database

import (
	"database/sql"
	"fmt"

	"project_sem/csvdata"
)

// InsertStats contains result of inserting prices into DB
type InsertStats struct {
	InsertedCount   int
	DuplicatesCount int
}

// TotalStats contains aggregate statistics for all prices in DB
type TotalStats struct {
	TotalItems      int
	TotalCategories int
	TotalPrice      string
}

const insertPriceQuery = `
INSERT INTO prices (id, create_date, name, category, price)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO NOTHING;
`

// InsertPrices adds prices to DB
// Records with existing IDs are skipped and counted as duplicates
func InsertPrices(db *sql.DB, prices []csvdata.Price) (InsertStats, error) {
	var stats InsertStats

	tx, err := db.Begin()
	if err != nil {
		return stats, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(insertPriceQuery)
	if err != nil {
		return stats, fmt.Errorf("prepare insert statement: %w", err)
	}
	defer stmt.Close()

	for _, price := range prices {
		result, err := stmt.Exec(
			price.ID,
			price.CreateDate,
			price.Name,
			price.Category,
			price.Price,
		)
		if err != nil {
			return stats, fmt.Errorf(
				"insert price with ID %d: %w",
				price.ID,
				err,
			)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return stats, fmt.Errorf("get affected rows: %w", err)
		}

		if rowsAffected == 1 {
			stats.InsertedCount++
		} else {
			stats.DuplicatesCount++
		}
	}

	if err := tx.Commit(); err != nil {
		return stats, fmt.Errorf("commit transaction: %w", err)
	}

	return stats, nil
}

// GetTotals returns aggregate statistics for all records in DB
func GetTotals(db *sql.DB) (TotalStats, error) {
	var stats TotalStats

	query := `
	SELECT
		COUNT(*),
		COUNT(DISTINCT category),
		COALESCE(SUM(price), 0)::text
	FROM prices;
	`

	err := db.QueryRow(query).Scan(
		&stats.TotalItems,
		&stats.TotalCategories,
		&stats.TotalPrice,
	)
	if err != nil {
		return stats, fmt.Errorf("get price totals: %w", err)
	}

	return stats, nil
}
