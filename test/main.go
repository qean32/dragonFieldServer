package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

import "time"

type IdType struct {
	Id int `json:"id" gorm:"primaryKey;autoIncrement"`
}

type Category struct {
	IdType
	Name string `json:"name" gorm:"not null;size:255"`
}

type SubCategory struct {
	IdType
	Name     string `json:"name" gorm:"not null;size:255"`
	Category int    `json:"category" gorm:"index;not null"` // FK -> Category.Id
}

type Card struct {
	IdType

	CategoryId    int `json:"categoryId"    gorm:"index;not null"`
	SubCategoryId int `json:"subCategoryId" gorm:"index;not null"`
	AuthorId      int `json:"authorId"      gorm:"index;not null"`

	Category    *Category    `json:"category,omitempty"    gorm:"foreignKey:CategoryID"`
	SubCategory *SubCategory `json:"subCategory,omitempty" gorm:"foreignKey:SubCategoryID"`
	Author      *User        `json:"author,omitempty"      gorm:"foreignKey:AuthorID"`

	Name        string `json:"name"        gorm:"not null;size:255"`
	SubTitle    string `json:"subtitle"    gorm:"size:255"`
	Description string `json:"description" gorm:"type:text"`

	Label   string   `json:"label" gorm:"size:255"`
	Gallery []string `json:"gallery" gorm:"serializer:json;type:jsonb"`

	Tags []string `json:"tags" gorm:"serializer:json;type:jsonb"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Tag struct {
	IdType
	Name string `json:"name" gorm:"not null;uniqueIndex;size:100"`
}

type User struct {
	IdType
	Name  string `json:"name"  gorm:"not null;size:255"`
	Email string `json:"email" gorm:"not null;uniqueIndex;size:255"`
	Bio   string `json:"bio"   gorm:"type:text"`
}

func main() {
	DB_HOST := "localhost"
	DB_PORT := "5432"
	DB_USER := "postgres"
	DB_PASSWORD := "zxczxc123"
	DB_NAME := "test_1234"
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

	if err := db.AutoMigrate(&Category{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&SubCategory{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&Card{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
	if err := db.AutoMigrate(&Tag{}); err != nil {
		log.Fatalf("ошибка миграции: %v", err)
	}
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
