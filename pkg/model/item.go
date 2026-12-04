package model

import "time"

type IDType struct {
	ID int `json:"id" gorm:"primaryKey;autoIncrement"`
}

type MediaType struct {
	Description string    `json:"description"`
	Author      int       `json:"author"`
	Label       string    `json:"label"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ItemType struct {
	IDType
	MediaType
	Tags    []string `json:"tags"    gorm:"serializer:json;type:jsonb"`
	Name    string   `json:"name"`
	Gallery []string `json:"gallery" gorm:"serializer:json;type:jsonb"`
	Kind    string   `json:"kind"` // "item"
}

func (ItemType) TableName() string { return "items" }
