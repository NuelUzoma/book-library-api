package repository

import (
	"github.com/nueluzoma/book-library-api/internal/domain"
)

// IBookRepository defines repository contract for Book Domain
type IBookRepository interface {
	GetAll(offset, limit int) ([]domain.Book, int64, error)
	GetByID(id uint) (*domain.Book, error)
	Create(book *domain.Book) error
	Update(id uint, book *domain.Book) error
	Delete(id uint) error
	Search(query string, offset, limit int) ([]domain.Book, int64, error)
	GetByAuthorID(authorID uint, offset, limit int) ([]domain.Book, int64, error)
	ExistsByISBN(isbn string) (bool, error)
	ExistsByISBNExcludingID(isbn string, id uint) (bool, error)
}

// IAuthorRepository defines repository contract for Author Domain
type IAuthorRepository interface {
	GetAll(offset, limit int) ([]domain.Author, int64, error)
	GetByID(id uint) (*domain.Author, error)
	Create(author *domain.Author) error
	Update(id uint, author *domain.Author) error
	Delete(id uint) error
	Exists(id uint) (bool, error)
	HasBooks(id uint) (bool, error)
}

// IUserRepository defines repository contract for User Domain
type IUserRepository interface {
	Create(user *domain.User) error
	FindByEmail(email string) (*domain.User, error)
	GetByID(id uint) (*domain.User, error)
	Update(id uint, user *domain.User) error
	UpdateRole(id uint, role string) error
}