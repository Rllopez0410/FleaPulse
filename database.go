package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "tarkov.db")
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
			item_id TEXT,
			item_price INTEGER,
			time_placed TEXT
		);
	`
	_, err := db.Exec(query)
	if err != nil {
		fmt.Println(err)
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
			(?, ?, ?);
	`
	_, err := db.Exec(query, item_id, item_price, time_placed)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

