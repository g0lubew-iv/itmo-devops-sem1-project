package database

import (
	"database/sql"
	"fmt"
	"time"

	"project_sem/csvdata"
)

type InsertStats struct {
	InsertedCount   int
	DuplicatesCount int
}

type TotalStats struct {
	TotalItems      int
	TotalCategories int
	TotalPrice      string
}

type PriceFilter struct {
	StartDate *time.Time
	EndDate   *time.Time
	MinPrice  *string
	MaxPrice  *string
}

const insertPriceQuery = `
INSERT INTO prices (id, create_date, name, category, price)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO NOTHING;
`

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
			return stats, fmt.Errorf("insert price with ID %d: %w", price.ID, err)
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

func GetPrices(db *sql.DB, filter PriceFilter) ([]csvdata.Price, error) {
	query := `
		SELECT id, create_date, name, category, price::text
		FROM prices
		WHERE ($1::date IS NULL OR create_date >= $1)
		  AND ($2::date IS NULL OR create_date <= $2)
		  AND ($3::numeric IS NULL OR price >= $3)
		  AND ($4::numeric IS NULL OR price <= $4)
		ORDER BY create_date, id;
	`

	rows, err := db.Query(
		query,
		filter.StartDate,
		filter.EndDate,
		filter.MinPrice,
		filter.MaxPrice,
	)
	if err != nil {
		return nil, fmt.Errorf("query prices: %w", err)
	}
	defer rows.Close()

	var prices []csvdata.Price

	for rows.Next() {
		var price csvdata.Price

		if err := rows.Scan(
			&price.ID,
			&price.CreateDate,
			&price.Name,
			&price.Category,
			&price.Price,
		); err != nil {
			return nil, fmt.Errorf("scan price: %w", err)
		}

		prices = append(prices, price)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate prices: %w", err)
	}

	return prices, nil
}
