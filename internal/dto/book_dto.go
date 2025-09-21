package dto

type CreateBookRequest struct {
	Title           string `json:"title" validate:"required,min=1,max=500"`
	ISBN            string `json:"isbn" validate:"required"`
	PublicationYear int    `json:"publication_year" validate:"required,min=1000,max=2024"`
	Genre           string `json:"genre" validate:"required,min=2,max=100"`
	AuthorID        uint   `json:"author_id" validate:"required"`
}

type UpdateBookRequest struct {
	Title           *string `json:"title,omitempty" validate:"omitempty,min=1,max=500"`
	ISBN            *string `json:"isbn,omitempty"`
	PublicationYear *int    `json:"publication_year,omitempty" validate:"omitempty,min=1000,max=2024"`
	Genre           *string `json:"genre,omitempty" validate:"omitempty,min=2,max=100"`
	AuthorID        *uint   `json:"author_id,omitempty"`
}