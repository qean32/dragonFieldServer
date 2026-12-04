package repository

import (
	"fmt"
	"os"
	"regexp"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var identRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,62}$`)

func Config(key string) string { return os.Getenv(key) }

func ensureDatabase() error {
	dbName := Config("DB_NAME")
	if !identRe.MatchString(dbName) {
		return fmt.Errorf("invalid DB_NAME: %q", dbName)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
		Config("DB_HOST"), Config("DB_PORT"), Config("DB_USER"), Config("DB_PASSWORD"),
	)

	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}

	var exists bool
	if err := admin.Raw("SELECT 1 FROM pg_database WHERE datname = ?", dbName).Scan(&exists).Error; err != nil {
		return fmt.Errorf("check database: %w", err)
	}
	if !exists {
		if err := admin.Exec(fmt.Sprintf(`CREATE DATABASE "%s"`, dbName)).Error; err != nil {
			return fmt.Errorf("create database: %w", err)
		}
	}
	return nil
}

func Open() (*gorm.DB, error) {
	if err := ensureDatabase(); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=%s",
		Config("DB_HOST"), Config("DB_PORT"), Config("DB_USER"), Config("DB_PASSWORD"),
		Config("DB_NAME"), Config("DB_TIMEZONE"),
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
