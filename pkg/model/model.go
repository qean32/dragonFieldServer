package model

import (
	"time"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type IdType struct {
	Id int `json:"id" gorm:"primaryKey;autoIncrement"`
}

type Timestamps struct {
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Category struct {
	IdType
	Name string `json:"name" gorm:"not null;size:255;uniqueIndex"`

	SubCategories []SubCategory `json:"subCategories,omitempty" gorm:"foreignKey:CategoryId;constraint:OnDelete:CASCADE;"`
}

type SubCategory struct {
	IdType
	Name string `json:"name" gorm:"not null;size:255;uniqueIndex:idx_subcategory_category_name,priority:2"`

	CategoryId int       `json:"categoryId" gorm:"index;not null;uniqueIndex:idx_subcategory_category_name,priority:1"`
	Category   *Category `json:"category,omitempty" gorm:"foreignKey:CategoryId"`
}

type Stat struct {
	IdType
	Name        string `json:"name"        gorm:"not null;size:255;uniqueIndex"`
	Description string `json:"description" gorm:"type:text"`
	Formula     string `json:"formula"     gorm:"type:text"`
}

type StatKit struct {
	IdType
	Name  string `json:"name" gorm:"not null;size:255;uniqueIndex"`
	Stats []Stat `json:"stats,omitempty" gorm:"many2many:statkit_stats;constraint:OnDelete:CASCADE;"`
}

type Card struct {
	IdType

	CategoryId    int  `json:"categoryId"    gorm:"index;not null"`
	SubCategoryId int  `json:"subCategoryId" gorm:"index;not null"`
	AuthorId      int  `json:"authorId"      gorm:"index;not null"`
	StatKitId     *int `json:"statKitId,omitempty" gorm:"index"`

	Attributes string `json:"attributes" gorm:"type:text"`

	Category    *Category    `json:"category,omitempty"    gorm:"foreignKey:CategoryId"`
	SubCategory *SubCategory `json:"subCategory,omitempty" gorm:"foreignKey:SubCategoryId"`
	Author      *User        `json:"author,omitempty"      gorm:"foreignKey:AuthorId"`
	StatKit     *StatKit     `json:"statKit,omitempty"     gorm:"foreignKey:StatKitId"`

	Name        string `json:"name"        gorm:"not null;size:255;index"`
	SubTitle    string `json:"subtitle"    gorm:"column:subtitle;size:255"`
	Description string `json:"description" gorm:"type:text"`

	Label   string   `json:"label" gorm:"size:255;index"`
	Gallery []string `json:"gallery" gorm:"serializer:json;type:jsonb"`

	Tags     []Tag     `json:"tags" gorm:"many2many:card_tags;constraint:OnDelete:CASCADE;"`
	Related  []Card    `json:"related,omitempty" gorm:"many2many:card_related;constraint:OnDelete:CASCADE;"`
	Comments []Comment `json:"comments,omitempty" gorm:"foreignKey:CardId;constraint:OnDelete:CASCADE;"`

	Timestamps
}

type Comment struct {
	IdType

	AuthorId int   `json:"authorId" gorm:"index;not null"`
	CardId   int   `json:"cardId"   gorm:"index;not null"`
	Author   *User `json:"author,omitempty" gorm:"foreignKey:AuthorId"`
	Card     *Card `json:"card,omitempty"   gorm:"foreignKey:CardId"`

	Message string   `json:"message" gorm:"not null;type:text"`
	Files   []string `json:"files"   gorm:"serializer:json;type:jsonb"`

	Timestamps
}

type Tag struct {
	IdType
	Name string `json:"name" gorm:"not null;uniqueIndex;size:100"`
}

type RefreshToken struct {
	IdType
	UserId     int        `json:"userId"    gorm:"index;not null"`
	TokenHash  string     `json:"-"         gorm:"not null;uniqueIndex;size:64"`
	Family     string     `json:"-"         gorm:"index;not null;size:36"`
	ExpiresAt  time.Time  `json:"expiresAt" gorm:"not null;index"`
	RevokedAt  *time.Time `json:"revokedAt,omitempty"`
	ReplacedBy string     `json:"-"         gorm:"size:64"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type User struct {
	IdType
	Name  string `json:"name"  gorm:"not null;size:255"`
	Email string `json:"email" gorm:"not null;uniqueIndex;size:255"`
	Bio   string `json:"bio"   gorm:"type:text"`
	Role  string `json:"role"  gorm:"not null;size:32;default:user;index"`

	ResetToken *string `json:"-" gorm:"uniqueIndex;size:64"`

	PasswordHash  string         `json:"-" gorm:"not null;size:255"`
	RefreshTokens []RefreshToken `json:"-" gorm:"foreignKey:UserId;constraint:OnDelete:CASCADE;"`

	Timestamps
}
