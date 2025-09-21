package repository

import (
	"strings"

	"gorm.io/gorm"
	"github.com/nueluzoma/book-library-api/internal/domain"
)

type BookRepository struct {
	db    *gorm.DB
}

func NewBookRepository(db *gorm.DB) IBookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) GetAll(offset, limit int) ([]domain.Book, int64, error) {
	var books []domain.Book
	var total int64

	if err := r.db.Model(&domain.Book{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Preload("Author").Offset(offset).Limit(limit).Find(&books).Error; err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

func (r *BookRepository) GetByID(id uint) (*domain.Book, error) {
	var book domain.Book
	if err := r.db.Preload("Author").First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *BookRepository) Create(book *domain.Book) error {
	return r.db.Create(book).Error
}

func (r *BookRepository) Update(id uint, book *domain.Book) error {
	return r.db.Model(&domain.Book{}).Where("id = ?", id).Updates(book).Error
}

func (r *BookRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Book{}, id).Error
}

func (r *BookRepository) Search(query string, offset, limit int) ([]domain.Book, int64, error) {
	var books []domain.Book
	var total int64

	searchTerm := "%" + strings.ToLower(query) + "%"

	searchQuery := r.db.Model(&domain.Book{}).
		Joins("LEFT JOIN authors ON books.author_id = authors.id").
		Where("LOWER(books.title) LIKE ? OR LOWER(books.genre) LIKE ? OR LOWER(authors.name) LIKE ?",
			searchTerm, searchTerm, searchTerm)

	if err := searchQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Preload("Author").
		Joins("LEFT JOIN authors ON books.author_id = authors.id").
		Where("LOWER(books.title) LIKE ? OR LOWER(books.genre) LIKE ? OR LOWER(authors.name) LIKE ?",
			searchTerm, searchTerm, searchTerm).
		Offset(offset).Limit(limit).Find(&books).Error; err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

func (r *BookRepository) GetByAuthorID(authorID uint, offset, limit int) ([]domain.Book, int64, error) {
	var books []domain.Book
	var total int64

	if err := r.db.Model(&domain.Book{}).Where("author_id = ?", authorID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Preload("Author").Where("author_id = ?", authorID).
		Offset(offset).Limit(limit).Find(&books).Error; err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

func (r *BookRepository) ExistsByISBN(isbn string) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Book{}).Where("isbn = ?", isbn).Count(&count).Error
	return count > 0, err
}

func (r *BookRepository) ExistsByISBNExcludingID(isbn string, id uint) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Book{}).Where("isbn = ? AND id != ?", isbn, id).Count(&count).Error
	return count > 0, err
}
