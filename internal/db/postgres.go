package db

import (
	"fmt"
	"secure-api-saas/internal/config"
	"secure-api-saas/internal/model"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres(cfg *config.Config) (*gorm.DB, error) {
	// Create database if it doesn't exist
	if err := createDatabaseIfNotExists(cfg.DatabaseURL); err != nil {
		return nil, fmt.Errorf("failed to create database: %w", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

func createDatabaseIfNotExists(databaseURL string) error {

	// Parse PostgreSQL connection string parameters
	params := parsePostgresConnectionString(databaseURL)
	dbName := params["dbname"]

	// Create connection string for postgres database
	postgresURL := createPostgresConnectionString(params, "postgres")

	// Connect to postgres database
	db, err := gorm.Open(postgres.Open(postgresURL), &gorm.Config{})
	if err != nil {
		return err
	}
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	// Check if database exists
	var exists bool
	err = db.Raw("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = ?)", dbName).Scan(&exists).Error
	if err != nil {
		return err
	}

	if !exists {
		// Create the database
		err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName)).Error
		if err != nil {
			return err
		}
	}

	return nil
}

func parsePostgresConnectionString(connStr string) map[string]string {
	params := make(map[string]string)
	parts := strings.Fields(connStr)
	for _, part := range parts {
		if strings.Contains(part, "=") {
			kv := strings.SplitN(part, "=", 2)
			if len(kv) == 2 {
				params[kv[0]] = kv[1]
			}
		}
	}
	return params
}

func createPostgresConnectionString(params map[string]string, dbname string) string {
	var parts []string
	for k, v := range params {
		if k == "dbname" {
			parts = append(parts, fmt.Sprintf("%s=%s", k, dbname))
		} else {
			parts = append(parts, fmt.Sprintf("%s=%s", k, v))
		}
	}
	return strings.Join(parts, " ")
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Tenant{},
		&model.Plan{},
		&model.Subscription{},
	)
}
