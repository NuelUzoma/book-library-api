package services

import (
	"fmt"
	"time"

	"github.com/patrickmn/go-cache"

	"github.com/nueluzoma/book-library-api/internal/domain"
	"github.com/nueluzoma/book-library-api/internal/dto"
	"github.com/nueluzoma/book-library-api/internal/constants"
)

// CacheService handles caching operations
type CacheService struct {
	cache *cache.Cache
}

// NewCacheService creates a new cache service
func NewCacheService() *CacheService {
	// Create cache with default expiration of 15 minutes and cleanup every 30 minutes
	c := cache.New(15*time.Minute, 30*time.Minute)
	
	return &CacheService{
		cache: c,
	}
}

// Book cache methods

// GetBook retrieves a cached book
func (s *CacheService) GetBook(id uint) (*domain.Book, bool) {
	key := fmt.Sprintf(constants.BookKey, id)
	if item, found := s.cache.Get(key); found {
		if book, ok := item.(*domain.Book); ok {
			return book, true
		}
	}
	return nil, false
}

// SetBook caches a book
func (s *CacheService) SetBook(id uint, book *domain.Book, duration time.Duration) {
	key := fmt.Sprintf(constants.BookKey, id)
	s.cache.Set(key, book, duration)
}

// GetBooksPage retrieves cached books page
func (s *CacheService) GetBooksPage(page, pageSize int) (*dto.PaginatedResponse, bool) {
	key := fmt.Sprintf(constants.BooksPageKey, page, pageSize)
	if item, found := s.cache.Get(key); found {
		if response, ok := item.(*dto.PaginatedResponse); ok {
			return response, true
		}
	}
	return nil, false
}

// SetBooksPage caches books page
func (s *CacheService) SetBooksPage(page, pageSize int, response *dto.PaginatedResponse, duration time.Duration) {
	key := fmt.Sprintf(constants.BooksPageKey, page, pageSize)
	s.cache.Set(key, response, duration)
}

// GetBooksByAuthor retrieves cached books by author
func (s *CacheService) GetBooksByAuthor(authorID uint, page, pageSize int) (*dto.PaginatedResponse, bool) {
	key := fmt.Sprintf(constants.BooksByAuthorKey, authorID, page, pageSize)
	if item, found := s.cache.Get(key); found {
		if response, ok := item.(*dto.PaginatedResponse); ok {
			return response, true
		}
	}
	return nil, false
}

// SetBooksByAuthor caches books by author
func (s *CacheService) SetBooksByAuthor(authorID uint, page, pageSize int, response *dto.PaginatedResponse, duration time.Duration) {
	key := fmt.Sprintf(constants.BooksByAuthorKey, authorID, page, pageSize)
	s.cache.Set(key, response, duration)
}

// GetBookSearch retrieves cached book search results
func (s *CacheService) GetBookSearch(query string, page, pageSize int) (*dto.PaginatedResponse, bool) {
	key := fmt.Sprintf(constants.BookSearchKey, query, page, pageSize)
	if item, found := s.cache.Get(key); found {
		if response, ok := item.(*dto.PaginatedResponse); ok {
			return response, true
		}
	}
	return nil, false
}

// SetBookSearch caches book search results
func (s *CacheService) SetBookSearch(query string, page, pageSize int, response *dto.PaginatedResponse, duration time.Duration) {
	key := fmt.Sprintf(constants.BookSearchKey, query, page, pageSize)
	s.cache.Set(key, response, duration)
}

// Author cache methods

// GetAuthor retrieves a cached author
func (s *CacheService) GetAuthor(id uint) (*domain.Author, bool) {
	key := fmt.Sprintf(constants.AuthorKey, id)
	if item, found := s.cache.Get(key); found {
		if author, ok := item.(*domain.Author); ok {
			return author, true
		}
	}
	return nil, false
}

// SetAuthor caches an author
func (s *CacheService) SetAuthor(id uint, author *domain.Author, duration time.Duration) {
	key := fmt.Sprintf(constants.AuthorKey, id)
	s.cache.Set(key, author, duration)
}

// GetAuthorsPage retrieves cached authors page
func (s *CacheService) GetAuthorsPage(page, pageSize int) (*dto.PaginatedResponse, bool) {
	key := fmt.Sprintf(constants.AuthorsPageKey, page, pageSize)
	if item, found := s.cache.Get(key); found {
		if response, ok := item.(*dto.PaginatedResponse); ok {
			return response, true
		}
	}
	return nil, false
}

// SetAuthorsPage caches authors page
func (s *CacheService) SetAuthorsPage(page, pageSize int, response *dto.PaginatedResponse, duration time.Duration) {
	key := fmt.Sprintf(constants.AuthorsPageKey, page, pageSize)
	s.cache.Set(key, response, duration)
}

// User cache methods

// GetUser retrieves a cached user
func (s *CacheService) GetUser(id uint) (*domain.User, bool) {
	key := fmt.Sprintf(constants.UserKey, id)
	if item, found := s.cache.Get(key); found {
		if user, ok := item.(*domain.User); ok {
			return user, true
		}
	}
	return nil, false
}

// SetUser caches a user
func (s *CacheService) SetUser(id uint, user *domain.User, duration time.Duration) {
	key := fmt.Sprintf(constants.UserKey, id)
	s.cache.Set(key, user, duration)
}

// GetUserByEmail retrieves a cached user by email
func (s *CacheService) GetUserByEmail(email string) (*domain.User, bool) {
	key := fmt.Sprintf(constants.UserByEmailKey, email)
	if item, found := s.cache.Get(key); found {
		if user, ok := item.(*domain.User); ok {
			return user, true
		}
	}
	return nil, false
}

// SetUserByEmail caches a user by email
func (s *CacheService) SetUserByEmail(email string, user *domain.User, duration time.Duration) {
	key := fmt.Sprintf(constants.UserByEmailKey, email)
	s.cache.Set(key, user, duration)
}

// GetUserByUsername retrieves a cached user by username
func (s *CacheService) GetUserByUsername(username string) (*domain.User, bool) {
	key := fmt.Sprintf(constants.UserByUsernameKey, username)
	if item, found := s.cache.Get(key); found {
		if user, ok := item.(*domain.User); ok {
			return user, true
		}
	}
	return nil, false
}

// SetUserByUsername caches a user by username
func (s *CacheService) SetUserByUsername(username string, user *domain.User, duration time.Duration) {
	key := fmt.Sprintf(constants.UserByUsernameKey, username)
	s.cache.Set(key, user, duration)
}

// GetUsersPage retrieves cached users page
func (s *CacheService) GetUsersPage(page, pageSize int) (*dto.PaginatedResponse, bool) {
	key := fmt.Sprintf(constants.UsersPageKey, page, pageSize)
	if item, found := s.cache.Get(key); found {
		if response, ok := item.(*dto.PaginatedResponse); ok {
			return response, true
		}
	}
	return nil, false
}

// SetUsersPage caches users page
func (s *CacheService) SetUsersPage(page, pageSize int, response *dto.PaginatedResponse, duration time.Duration) {
	key := fmt.Sprintf(constants.UsersPageKey, page, pageSize)
	s.cache.Set(key, response, duration)
}

// Authentication cache methods

// IsTokenBlacklisted checks if a token is cached as blacklisted
func (s *CacheService) IsTokenBlacklisted(token string) bool {
	key := fmt.Sprintf(constants.TokenBlacklistKey, token)
	_, found := s.cache.Get(key)
	return found
}

// BlacklistToken caches a token as blacklisted
func (s *CacheService) BlacklistToken(token string, expiresAt time.Time) {
	key := fmt.Sprintf(constants.TokenBlacklistKey, token)
	duration := time.Until(expiresAt)
	if duration > 0 {
		s.cache.Set(key, true, duration)
	}
}

// Cache invalidation methods

// InvalidateBook removes book from cache
func (s *CacheService) InvalidateBook(id uint) {
	key := fmt.Sprintf(constants.BookKey, id)
	s.cache.Delete(key)
}

// InvalidateBookPages removes all cached book pages
func (s *CacheService) InvalidateBookPages() {
	s.invalidatePattern("books:page:")
}

// InvalidateBooksByAuthor removes cached books by author
func (s *CacheService) InvalidateBooksByAuthor(authorID uint) {
	pattern := fmt.Sprintf("books:author:%d:", authorID)
	s.invalidatePattern(pattern)
}

// InvalidateBookSearch removes cached book search results
func (s *CacheService) InvalidateBookSearch() {
	s.invalidatePattern("books:search:")
}

// InvalidateAuthor removes author from cache
func (s *CacheService) InvalidateAuthor(id uint) {
	key := fmt.Sprintf(constants.AuthorKey, id)
	s.cache.Delete(key)
}

// InvalidateAuthorPages removes all cached author pages
func (s *CacheService) InvalidateAuthorPages() {
	s.invalidatePattern("authors:page:")
}

// InvalidateUser removes user from cache
func (s *CacheService) InvalidateUser(id uint) {
	key := fmt.Sprintf(constants.UserKey, id)
	s.cache.Delete(key)
}

// InvalidateUserByEmail removes user from email cache
func (s *CacheService) InvalidateUserByEmail(email string) {
	key := fmt.Sprintf(constants.UserByEmailKey, email)
	s.cache.Delete(key)
}

// InvalidateUserByUsername removes user from username cache
func (s *CacheService) InvalidateUserByUsername(username string) {
	key := fmt.Sprintf(constants.UserByUsernameKey, username)
	s.cache.Delete(key)
}

// InvalidateUserPages removes all cached user pages
func (s *CacheService) InvalidateUserPages() {
	s.invalidatePattern("users:page:")
}

// Utility methods

// invalidatePattern removes all cache entries matching a pattern
func (s *CacheService) invalidatePattern(pattern string) {
	items := s.cache.Items()
	for key := range items {
		if len(key) >= len(pattern) && key[:len(pattern)] == pattern {
			s.cache.Delete(key)
		}
	}
}

// Clear removes all items from cache
func (s *CacheService) Clear() {
	s.cache.Flush()
}

// Stats returns cache statistics
func (s *CacheService) Stats() (int, int) {
	return s.cache.ItemCount(), len(s.cache.Items())
}

// Cleanup manually triggers cache cleanup
func (s *CacheService) Cleanup() {
	s.cache.DeleteExpired()
}

// Get retrieves any item from cache
func (s *CacheService) Get(key string) (interface{}, bool) {
	return s.cache.Get(key)
}

// Set stores any item in cache
func (s *CacheService) Set(key string, value interface{}, duration time.Duration) {
	s.cache.Set(key, value, duration)
}

// Delete removes an item from cache
func (s *CacheService) Delete(key string) {
	s.cache.Delete(key)
}

// Exists checks if a key exists in cache
func (s *CacheService) Exists(key string) bool {
	_, found := s.cache.Get(key)
	return found
}