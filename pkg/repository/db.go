package repository

import (
	"dragonfieldserver/pkg/model"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Config(key string) string { return os.Getenv(key) }

func Open() (*gorm.DB, error) {
	host := Config("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := Config("DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := Config("DB_USER")
	if user == "" {
		user = "postgres"
	}
	password := Config("DB_PASSWORD")
	if password == "" {
		password = "zxczxc123"
	}
	name := Config("DB_NAME")
	if name == "" {
		name = "dragonfielddb"
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Europe/Samara",
		host, port, user, password, name,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.AutoMigrate(&model.Category{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&model.SubCategory{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&model.Tag{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&model.RefreshToken{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&model.Card{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	return db, nil
}
