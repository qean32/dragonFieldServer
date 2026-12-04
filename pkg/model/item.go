package model

import "time"

type IdType struct {
	Id int `json:"id" gorm:"primaryKey;autoIncrement"`
}

type Union struct {
	IdType
	Name        string    `json:"name"`
	Kind        string    `json:"kind"` // "item"
	Description string    `json:"description"`
	Author      int       `json:"author"`
	Label       string    `json:"label"`
	Tags        []string  `json:"tags"    gorm:"serializer:json;type:jsonb"`
	Gallery     []string  `json:"gallery" gorm:"serializer:json;type:jsonb"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// ==========================================
// 2. СУЩНОСТИ (entities)
// ==========================================

type ItemType struct {
	Union
}

type MapType struct {
	Union
}

type MechanicsType struct {
	Union
}

type EntityType struct {
	Union
}

type CharacterType struct {
	Union
	OtherNames []string `json:"otherNames"`
}

// RelatedType — плоская структура для поля Related.
// Так как в Go нет union-типов, мы объединяем все возможные поля.
// Поле Kind подскажет фронтенду, какой именно это тип.
type RelatedType struct {
	Union
	OtherNames []string `json:"otherNames,omitempty"` // только для character
}

// ==========================================
// 3. ПРОЧИЕ МОДЕЛИ (tag, user)
// ==========================================

type TagType struct {
	IdType
	Name string `json:"name"`
}

type UserStats struct {
	Works int `json:"works"`
}

type UserType struct {
	IdType
	Email string    `json:"email"`
	Bio   string    `json:"bio"`
	Name  string    `json:"name"`
	Stats UserStats `json:"stats"`
}
