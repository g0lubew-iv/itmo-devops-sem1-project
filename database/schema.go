package database

import (
	"database/sql"
	"fmt"
)

const createPricesTable = `
CREATE TABLE IF NOT EXISTS prices (
    id BIGINT PRIMARY KEY,
    create_date DATE NOT NULL,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    price NUMERIC(14, 2) NOT NULL CHECK (price > 0)
);`

func InitSchema(db *sql.DB) error {
	if _, err := db.Exec(createPricesTable); err != nil {
		return fmt.Errorf("create prices table: %w", err)
	}

	return nil
}
