package dto

type CreateAuthorRequest struct {
	Name      string `json:"name" validate:"required,min=2,max=255"`
	Biography string `json:"biography"`
	BirthYear int    `json:"birth_year" validate:"min=1000,max=2024"`
}

type UpdateAuthorRequest struct {
	Name      *string `json:"name,omitempty" validate:"omitempty,min=2,max=255"`
	Biography *string `json:"biography,omitempty"`
	BirthYear *int    `json:"birth_year,omitempty" validate:"omitempty,min=1000,max=2024"`
}