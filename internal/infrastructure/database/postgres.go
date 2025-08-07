/**
 * @file: postgres.go
 * @description: Подключение к PostgreSQL и миграции
 * @dependencies: database/sql, lib/pq, config
 * @created: 2024-01-15
 */

package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"github.com/proxytracker/app/internal/config"
)

// NewPostgresConnection создает новое подключение к PostgreSQL
func NewPostgresConnection(cfg *config.DatabaseConfig) (*sql.DB, error) {
	dsn := cfg.GetDSN()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Настройка пула соединений
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// RunMigrations выполняет миграции базы данных
func RunMigrations(db *sql.DB) error {
	migrations := []string{
		createSessionsTable,
		createIndexes,
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("failed to run migration %d: %w", i+1, err)
		}
	}

	return nil
}

// SQL миграции
const createSessionsTable = `
CREATE TABLE IF NOT EXISTS sessions (
    id UUID PRIMARY KEY,
    msg TEXT NOT NULL,
    request_time TIMESTAMP NOT NULL,
    response TEXT,
    response_time TIMESTAMP,
    status INTEGER,
    error TEXT,
    duration_ms INTEGER,
    target_url TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
`

const createIndexes = `
CREATE INDEX IF NOT EXISTS idx_sessions_request_time ON sessions(request_time);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status);
CREATE INDEX IF NOT EXISTS idx_sessions_duration ON sessions(duration_ms);
CREATE INDEX IF NOT EXISTS idx_sessions_created_at ON sessions(created_at);
`
