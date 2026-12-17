package database

import (
	"database/sql"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open() (*sql.DB, error) {
	dbURL := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", dbURL)

	if err != nil {
		slog.Error("Failed to open database!", "error", err)
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		slog.Error("Failed to connect to database!", "error", err)
		return nil, err
	}

	return db, nil
}
