package repository

import (
	"database/sql"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewGorm creates a new GORM database instance (*gorm.DB).
// It uses the provided generic SQL connection pool (*sql.DB) and selects the
// appropriate GORM dialect based on the driver name from the configuration.
func NewGorm(db *sql.DB, driver string) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch driver {
	case "mysql":
		dialector = mysql.New(mysql.Config{
			Conn: db,
		})
	case "postgres":
		dialector = postgres.New(postgres.Config{
			Conn: db,
		})
	default:
		return nil, fmt.Errorf("unsupported database driver for gorm: %s", driver)
	}

	// Open GORM connection
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open gorm connection: %w", err)
	}

	return gormDB, nil
}
