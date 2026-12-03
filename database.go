package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "fleapulse.db")
	if err != nil {
		return nil, err
	}

	return db, nil
}

func createTableItems(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS items (
			id TEXT PRIMARY KEY UNIQUE,
			name TEXT
		);
	`
	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func createTablePrices(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS prices (
			id INTEGER PRIMARY KEY UNIQUE,
			item_id TEXT NOT NULL,
			item_price INTEGER,
			time_placed TEXT NOT NULL,
			UNIQUE(item_id, time_placed)
		);
	`
	_, err := db.Exec(query)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func createTableConfig(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS config (
			id INTEGER PRIMARY KEY UNIQUE,
			mode TEXT,
			rate INTEGER,
			price_history_limit INTEGER,
			profit_margin INTEGER,
			retain_rate INTEGER
		);
	`
	_, err := db.Exec(query)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func updateConfigDB(setting string, value any, db *sql.DB) error {
	var query string

	switch setting {
		case "mode":
			query = "UPDATE config SET mode = ? WHERE id = 1"
		case "rate":
			query = "UPDATE config SET rate = ? WHERE id = 1"
		case "price_history_limit":
			query = "UPDATE config SET price_history_limit = ? WHERE id = 1"
		case "profit_margin":
			query = "UPDATE config SET profit_margin = ? WHERE id = 1"
		case "retain_rate":
			query = "UPDATE config SET retain_rate = ? WHERE id = 1"
			
		default:
			fmt.Println("Invalid setting...")
			return fmt.Errorf("invalid setting: %s", setting)
	}
	_, err := db.Exec(query, value)
	if err != nil {
		return err
	}
	return nil
}

func insertConfigDB(db *sql.DB) error {
	query := `
		INSERT INTO config 
			(id, mode, rate, price_history_limit, profit_margin, retain_rate)
		VALUES 
			(1, 'pve', 50, 10, 1000, 10)
		`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func insertItemDB(id, name string, db *sql.DB) error {
	query := `
		INSERT into 
			items (id, name)
		VALUES
			(?, ?)
		ON CONFLICT(id) DO UPDATE SET name = excluded.name;
	`
	_, err := db.Exec(query, id, name)
	if err != nil {
		return err
	}

	return nil
}

func insertPriceDB(item_price int, item_id, time_placed string, db *sql.DB) error {
	query := `
		INSERT into 
			prices (item_id, item_price, time_placed)
		VALUES
			(?, ?, ?)
		ON CONFLICT(item_id, time_placed) DO NOTHING;
	`

	_, err := db.Exec(query, item_id, item_price, time_placed)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func retrieveAvgDB(db *sql.DB) (map[string]int, error) {
	query := `
		SELECT
			item_id,
			CAST(ROUND(AVG(item_price)) AS INTEGER) AS avg_price
		FROM
			prices
		GROUP BY
			item_id
	`

	rows, err := db.Query(query)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	defer rows.Close()

	var avgPriceMap = make(map[string]int)

	for rows.Next() {
		var itemId string
		var avgPrice int

		if err := rows.Scan(&itemId, &avgPrice); err != nil {
			fmt.Println(err)
			return nil, err
		}

		avgPriceMap[itemId] = avgPrice
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return avgPriceMap, nil
}

func retentionPolicyDB(limitNum int, db *sql.DB) error {
	query := `
		DELETE FROM prices 
		WHERE id IN (
			SELECT 
			id 
			FROM (
				SELECT *, ROW_NUMBER() OVER (PARTITION BY item_id ORDER BY time_placed DESC) AS row_id 
				FROM prices) 
			WHERE row_id > ?);
	`

	if _, err := db.Exec(query, limitNum); err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func countDB(db *sql.DB) (int, error) {
	query := `
		SELECT
			COUNT(*)
		FROM
			prices;
	`
	var count int

	if err := db.QueryRow(query).Scan(&count); err != nil {
		fmt.Println(err)
		return count, err
	}

	return count, nil
}

func countConfigDB(db *sql.DB) (int, error) {
	query := `
		SELECT
			COUNT(*)
		FROM
			config;
	`
	var count int

	if err := db.QueryRow(query).Scan(&count); err != nil {
		fmt.Println(err)
		return count, err
	}

	return count, nil
}

func populateConfigDB(db *sql.DB) error {
	query := `
		SELECT
			mode, rate, price_history_limit, profit_margin, retain_rate
		FROM
			config
		WHERE
			id = 1;
	`
	if err := db.QueryRow(query).Scan(&newConfig.mode, &newConfig.rate, &newConfig.price_history_limit, &newConfig.profitMargin, &newConfig.retainRate); err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

