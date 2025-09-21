package domain

import (
	"time"

	"gorm.io/gorm"
)

type Book struct {
	ID              uint           `json:"id" gorm:"primarykey"`
	Title           string         `json:"title" gorm:"not null;size:500"`
	ISBN            string         `json:"isbn" gorm:"uniqueIndex;size:20"`
	PublicationYear int            `json:"publication_year"`
	Genre           string         `json:"genre" gorm:"size:100"`
	AuthorID        uint           `json:"author_id"`
	Author          Author         `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}
