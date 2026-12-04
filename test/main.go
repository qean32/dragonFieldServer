package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Email string `gorm:"uniqueIndex"`
}

func main() {
	DB_HOST := "localhost"
	DB_PORT := "5432"
	DB_USER := "postgres"
	DB_PASSWORD := ""
	DB_NAME := "test123"
	// DB_TIMEZONE := "Europe / Moscow"

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("не удалось подключиться: %v", err)
	}
	fmt.Println("Подключение успешно!")

	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}

	db.Create(&User{Name: "Иван", Email: "ivan@example.com"})
	result := db.Model(&User{}).Where("id = ?", 1).Update("name", "Женя")
	if result.Error != nil {
		log.Fatalf("ошибка обновления: %v", result.Error)
	}
	fmt.Println("обновлено строк:", result.RowsAffected)

	var users []User
	db.Find(&users)
	fmt.Println(users)
}
