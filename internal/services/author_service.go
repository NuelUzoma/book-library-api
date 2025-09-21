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

type AuthorService struct {
	authorRepo   repository.IAuthorRepository
	bookRepo     repository.IBookRepository
	cacheService *CacheService
}

// DI
func NewAuthorService(authorRepo repository.IAuthorRepository, bookRepo repository.IBookRepository, cacheService *CacheService) *AuthorService {
	return &AuthorService{
		authorRepo: 	authorRepo,
		bookRepo:   	bookRepo,
		cacheService: 	cacheService,
	}
}

func (s *AuthorService) GetAuthors(pagination *dto.PaginationQuery) (*dto.PaginatedResponse, error) {
	// Try to get from cache first
	if cached, found := s.cacheService.GetAuthorsPage(pagination.GetPage(), pagination.GetPageSize()); found {
		return cached, nil
	}

	authors, total, err := s.authorRepo.GetAll(pagination.GetOffset(), pagination.GetPageSize())
	if err != nil {
		return nil, err
	}

	response := &dto.PaginatedResponse{
		Data:       authors,
		Page:       pagination.GetPage(),
		PageSize:   pagination.GetPageSize(),
		TotalCount: total,
		TotalPages: int(math.Ceil(float64(total) / float64(pagination.GetPageSize()))),
	}

	// Cache the response
	s.cacheService.SetAuthorsPage(pagination.GetPage(), pagination.GetPageSize(), response, constants.MediumDuration)

	return response, nil
}

func (s *AuthorService) GetAuthorByID(id uint) (*domain.Author, error) {
	// Try to get from cache first
	if cached, found := s.cacheService.GetAuthor(id); found {
		return cached, nil
	}

	author, err := s.authorRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerrors.ErrAuthorNotFound
		}
		return nil, err
	}

	// Cache the author
	s.cacheService.SetAuthor(id, author, constants.LongDuration)

	return author, nil
}

func (s *AuthorService) CreateAuthor(req *dto.CreateAuthorRequest) (*domain.Author, error) {
	author := &domain.Author{
		Name:      req.Name,
		Biography: req.Biography,
		BirthYear: req.BirthYear,
	}

	if err := s.authorRepo.Create(author); err != nil {
		return nil, err
	}

	// Cache the new author
	s.cacheService.SetAuthor(author.ID, author, constants.LongDuration)

	// Invalidate author pages cache since we added a new author
	s.cacheService.InvalidateAuthorPages()

	return author, nil
}

func (s *AuthorService) UpdateAuthor(id uint, req *dto.UpdateAuthorRequest) (*domain.Author, error) {
	existingAuthor, err := s.authorRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerrors.ErrAuthorNotFound
		}
		return nil, err
	}

	if req.Name != nil {
		existingAuthor.Name = *req.Name
	}
	if req.Biography != nil {
		existingAuthor.Biography = *req.Biography
	}
	if req.BirthYear != nil {
		existingAuthor.BirthYear = *req.BirthYear
	}

	if err := s.authorRepo.Update(id, existingAuthor); err != nil {
		return nil, err
	}

	updatedAuthor, err := s.authorRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Update cache with new data
	s.cacheService.SetAuthor(id, updatedAuthor, constants.LongDuration)

	// Invalidate author pages cache since author data changed
	s.cacheService.InvalidateAuthorPages()

	// Also invalidate books by author cache since author name might have changed
	// and it could affect book displays that include author information
	s.cacheService.InvalidateBooksByAuthor(id)

	return updatedAuthor, nil
}

func (s *AuthorService) DeleteAuthor(id uint) error {
	_, err := s.authorRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return serviceerrors.ErrAuthorNotFound
		}
		return err
	}

	hasBooks, err := s.authorRepo.HasBooks(id)
	if err != nil {
		return err
	}
	if hasBooks {
		return serviceerrors.ErrAuthorHasBooks
	}

	if err := s.authorRepo.Delete(id); err != nil {
		return err
	}

	// Invalidate caches
	s.cacheService.InvalidateAuthor(id)
	s.cacheService.InvalidateAuthorPages()
	s.cacheService.InvalidateBooksByAuthor(id)

	return nil
}

func (s *AuthorService) GetBooksByAuthor(authorID uint, pagination *dto.PaginationQuery) (*dto.PaginatedResponse, error) {
	// Try to get from cache first
	if cached, found := s.cacheService.GetBooksByAuthor(authorID, pagination.GetPage(), pagination.GetPageSize()); found {
		return cached, nil
	}

	// Check if author exists (try cache first)
	if _, found := s.cacheService.GetAuthor(authorID); !found {
		// Not in cache, check database
		_, err := s.authorRepo.GetByID(authorID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, serviceerrors.ErrAuthorNotFound
			}
			return nil, err
		}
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