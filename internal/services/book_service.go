package services

import (
	"errors"
	"math"

	"gorm.io/gorm"

	"github.com/nueluzoma/book-library-api/internal/domain"
	"github.com/nueluzoma/book-library-api/internal/dto"
	"github.com/nueluzoma/book-library-api/internal/repository"
	"github.com/nueluzoma/book-library-api/internal/constants"
	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
)

type BookService struct {
	bookRepo   		repository.IBookRepository
	authorRepo 		repository.IAuthorRepository
	cacheService 	*CacheService
}

// DI
func NewBookService(bookRepo repository.IBookRepository, authorRepo repository.IAuthorRepository, cacheService *CacheService) *BookService {
	return &BookService{
		bookRepo:   bookRepo,
		authorRepo: authorRepo,
		cacheService: cacheService,
	}
}

func (s *BookService) GetBooks(pagination *dto.PaginationQuery) (*dto.PaginatedResponse, error) {
	// Try to get from cache first
	if cached, found := s.cacheService.GetBooksPage(pagination.GetPage(), pagination.GetPageSize()); found {
		return cached, nil
	}

	books, total, err := s.bookRepo.GetAll(pagination.GetOffset(), pagination.GetPageSize())
	if err != nil {
		return nil, err
	}

	response := &dto.PaginatedResponse{
		Data:       books,
		Page:       pagination.GetPage(),
		PageSize:   pagination.GetPageSize(),
		TotalCount: total,
		TotalPages: int(math.Ceil(float64(total) / float64(pagination.GetPageSize()))),
	}

	// Cache the response
	s.cacheService.SetBooksPage(pagination.GetPage(), pagination.GetPageSize(), response, constants.MediumDuration)

	return response, nil
}

func (s *BookService) GetBookByID(id uint) (*domain.Book, error) {
	// Try to get from cache first
	if cached, found := s.cacheService.GetBook(id); found {
		return cached, nil
	}

	book, err := s.bookRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerrors.ErrBookNotFound
		}
		return nil, err
	}

	// Cache the book
	s.cacheService.SetBook(id, book, constants.LongDuration)

	return book, nil
}

func (s *BookService) CreateBook(req *dto.CreateBookRequest) (*domain.Book, error) {
	// Author must exist
	exists, err := s.authorRepo.Exists(req.AuthorID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, serviceerrors.ErrAuthorNotFound
	}

	// ISBN must be unique
	isbnExists, err := s.bookRepo.ExistsByISBN(req.ISBN)
	if err != nil {
		return nil, err
	}
	if isbnExists {
		return nil, serviceerrors.ErrISBNAlreadyExists
	}

	book := &domain.Book{
		Title:           req.Title,
		ISBN:            req.ISBN,
		PublicationYear: req.PublicationYear,
		Genre:           req.Genre,
		AuthorID:        req.AuthorID,
	}

	if err := s.bookRepo.Create(book); err != nil {
		return nil, err
	}

	createdBook, err := s.bookRepo.GetByID(book.ID)
	if err != nil {
		return nil, err
	}

	// Cache the new book
	s.cacheService.SetBook(createdBook.ID, createdBook, constants.LongDuration)

	// Invalidate related caches
	s.cacheService.InvalidateBookPages()
	s.cacheService.InvalidateBooksByAuthor(req.AuthorID)
	s.cacheService.InvalidateBookSearch()

	return createdBook, nil
}

func (s *BookService) UpdateBook(id uint, req *dto.UpdateBookRequest) (*domain.Book, error) {
	existingBook, err := s.bookRepo.GetByID(id)
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerrors.ErrBookNotFound
		}
		return nil, err
	}

	oldAuthorID := existingBook.AuthorID

	// Check if new author exists (if updating author)
	if req.AuthorID != nil {
		exists, err := s.authorRepo.Exists(*req.AuthorID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, serviceerrors.ErrAuthorNotFound
		}
	}

	// Check if ISBN already exists (if updating ISBN)
	if req.ISBN != nil {
		exists, err := s.bookRepo.ExistsByISBNExcludingID(*req.ISBN, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, serviceerrors.ErrISBNAlreadyExists
		}
	}

	// Only update non-nil fields
	if req.Title != nil {
		existingBook.Title = *req.Title
	}
	if req.ISBN != nil {
		existingBook.ISBN = *req.ISBN
	}
	if req.PublicationYear != nil {
		existingBook.PublicationYear = *req.PublicationYear
	}
	if req.Genre != nil {
		existingBook.Genre = *req.Genre
	}
	if req.AuthorID != nil {
		existingBook.AuthorID = *req.AuthorID
	}

	if err := s.bookRepo.Update(id, existingBook); err != nil {
		return nil, err
	}

	updatedBook, err := s.bookRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Update cache with new data
	s.cacheService.SetBook(id, updatedBook, constants.LongDuration)

	// Invalidate related caches
	s.cacheService.InvalidateBookPages()
	s.cacheService.InvalidateBooksByAuthor(oldAuthorID)
	if req.AuthorID != nil && *req.AuthorID != oldAuthorID {
		s.cacheService.InvalidateBooksByAuthor(*req.AuthorID)
	}
	s.cacheService.InvalidateBookSearch()

	return updatedBook, nil
}

func (s *BookService) DeleteBook(id uint) error {
	existingBook, err := s.bookRepo.GetByID(id)
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return serviceerrors.ErrBookNotFound
		}
		return err
	}
	if err := s.bookRepo.Delete(id); err != nil {
		return err
	}

	// Invalidate caches
	s.cacheService.InvalidateBook(id)
	s.cacheService.InvalidateBookPages()
	s.cacheService.InvalidateBooksByAuthor(existingBook.AuthorID)
	s.cacheService.InvalidateBookSearch()

	return nil
}

func (s *BookService) SearchBooks(searchQuery *dto.SearchQuery) (*dto.PaginatedResponse, error) {
	// Try to get from cache first
	if cached, found := s.cacheService.GetBookSearch(searchQuery.Query, searchQuery.GetPage(), searchQuery.GetPageSize()); found {
		return cached, nil
	}

	books, total, err := s.bookRepo.Search(searchQuery.Query, searchQuery.GetOffset(), searchQuery.GetPageSize())
	if err != nil {
		return nil, err
	}

	response := &dto.PaginatedResponse{
		Data:       books,
		Page:       searchQuery.GetPage(),
		PageSize:   searchQuery.GetPageSize(),
		TotalCount: total,
		TotalPages: int(math.Ceil(float64(total) / float64(searchQuery.GetPageSize()))),
	}

	// Cache the search results
	s.cacheService.SetBookSearch(searchQuery.Query, searchQuery.GetPage(), searchQuery.GetPageSize(), response, constants.ShortDuration)

	return response, nil
}

func (s *BookService) GetBooksByAuthor(authorID uint, pagination *dto.PaginationQuery) (*dto.PaginatedResponse, error) {
	// Try to get from cache first
	if cached, found := s.cacheService.GetBooksByAuthor(authorID, pagination.GetPage(), pagination.GetPageSize()); found {
		return cached, nil
	}

	exists, err := s.authorRepo.Exists(authorID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, serviceerrors.ErrAuthorNotFound
	}

	books, total, err := s.bookRepo.GetByAuthorID(authorID, pagination.GetOffset(), pagination.GetPageSize())
	if err != nil {
		return nil, err
	}

	response := &dto.PaginatedResponse{
		Data:       books,
		Page:       pagination.GetPage(),
		PageSize:   pagination.GetPageSize(),
		TotalCount: total,
		TotalPages: int(math.Ceil(float64(total) / float64(pagination.GetPageSize()))),
	}

	// Cache the response
	s.cacheService.SetBooksByAuthor(authorID, pagination.GetPage(), pagination.GetPageSize(), response, constants.MediumDuration)

	return response, nil
}