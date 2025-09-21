package repository

import (
	"gorm.io/gorm"
	"github.com/nueluzoma/book-library-api/internal/domain"
)

type AuthorRepository struct {
	db *gorm.DB
}

func NewAuthorRepository(db *gorm.DB) IAuthorRepository {
	return &AuthorRepository{db: db}
}

func (r *AuthorRepository) GetAll(offset, limit int) ([]domain.Author, int64, error) {
	var authors []domain.Author
	var total int64

	if err := r.db.Model(&domain.Author{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Offset(offset).Limit(limit).Find(&authors).Error; err != nil {
		return nil, 0, err
	}

	return authors, total, nil
}

func (r *AuthorRepository) GetByID(id uint) (*domain.Author, error) {
	var author domain.Author
	if err := r.db.First(&author, id).Error; err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *AuthorRepository) Create(author *domain.Author) error {
	return r.db.Create(author).Error
}

func (r *AuthorRepository) Update(id uint, author *domain.Author) error {
	return r.db.Model(&domain.Author{}).Where("id = ?", id).Updates(author).Error
}

func (r *AuthorRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Author{}, id).Error
}

func (r *AuthorRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Author{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *AuthorRepository) HasBooks(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Book{}).Where("author_id = ?", id).Count(&count).Error
	return count > 0, err
}
