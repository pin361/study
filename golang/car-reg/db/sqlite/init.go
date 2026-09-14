package sqlite

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3" // Pure Go/CGO compilation wrapper for SQLite
)

func Init() *sql.DB {
	// This will automatically create 'garage.db' in your project root if it doesn't exist
	db, err := sql.Open("sqlite3", "./garage.db")
	if err != nil {
		log.Fatalf("Failed to open SQLite database: %v", err)

		return nil
	}

	// Create tables if they don't exist yet
	schema := GetSqLiteSchema()

	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	return db
}
