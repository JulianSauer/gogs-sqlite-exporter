package database

import (
	"gogs-sqlite-exporter/logger"
	"log/slog"

	"database/sql"
	"errors"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

type RepositoryInfo struct {
	Name     string
	LastSync int64
	Size     int64
}

func init() {
	var err error
	db, err = connect()
	if err != nil {
		logger.Fatal(err)
	}
}

func connect() (*sql.DB, error) {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		return nil, errors.New("DB_PATH environment variable is not set")
	}

	database, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(1)

	if err := database.Ping(); err != nil {
		database.Close()
		return nil, err
	}

	return database, nil
}

func Close() error {
	return db.Close()
}

func Check() error {
	return db.Ping()
}

func CountRepositories() float64 {
	return count("SELECT COUNT(*) FROM repository")
}

func CountUsers() float64 {
	return count("SELECT COUNT(*) FROM user")
}

func CountMirrors() float64 {
	return count("SELECT COUNT(*) FROM repository WHERE is_mirror = 1")
}

func count(query string) float64 {
	var count float64
	if err := db.QueryRow(query).Scan(&count); err != nil {
		slog.Error("", "message", err)
	}
	return count
}

func GetRepositoryInfo() []RepositoryInfo {
	rows, err := db.Query(`
		SELECT
			r.name,
			m.updated_unix,
			r.size
		FROM mirror m
		JOIN repository r ON r.id = m.repo_id
	`)
	if err != nil {
		slog.Error("failed to query repository info", "error", err)
		return nil
	}
	defer rows.Close()

	var repositories []RepositoryInfo

	for rows.Next() {
		var repository RepositoryInfo

		if err := rows.Scan(&repository.Name, &repository.LastSync, &repository.Size); err != nil {
			slog.Error("failed to scan repository info", "error", err)
			return nil
		}

		repositories = append(repositories, repository)
	}

	if err := rows.Err(); err != nil {
		slog.Error("failed to iterate repository info", "error", err)
	}

	return repositories
}
