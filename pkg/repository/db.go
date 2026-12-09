package repository

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"dragonfieldserver/pkg/model"
)

func Config(key string) string { return os.Getenv(key) }

func Open() (*gorm.DB, error) {
	host := "localhost"
	port := "5432"
	user := "postgres"
	password := "zxczxc123"
	name := "dragonfielddb"

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Europe/Samara",
		host, port, user, password, name,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	return db, nil
}

func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("migrate: nil db")
	}

	if err := db.AutoMigrate(
		&model.Category{},
		&model.SubCategory{},
		&model.Tag{},
		&model.User{},
		&model.Card{},
		&model.Comment{},
		&model.RefreshToken{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}
