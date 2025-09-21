package domain

import (
	"time"

	"gorm.io/gorm"
)

type Author struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	Name      string         `json:"name" gorm:"not null;size:255"`
	Biography string         `json:"biography" gorm:"type:text"`
	BirthYear int            `json:"birth_year"`
	Books     []Book         `json:"books,omitempty" gorm:"foreignKey:AuthorID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
