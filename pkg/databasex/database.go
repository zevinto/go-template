package databasex

import (
	"database/sql"
	"fmt"
	"go-template/pkg/configx"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	_ "github.com/lib/pq"              // PostgreSQL driver
)

// New creates a new database connection pool (*sql.DB).
func NewDatabase(cfg *configx.DatabaseConfig) (*sql.DB, error) {
	// Get the Data Source Name (DSN) from the configuration
	dsn := cfg.GetDatabaseDSN()
	if dsn == "" {
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}

	// Open a new database connection pool
	db, err := sql.Open(cfg.Driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure the connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// Verify the connection is alive
	if err := db.Ping(); err != nil {
		_ = db.Close() // Close the connection pool if ping fails
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
