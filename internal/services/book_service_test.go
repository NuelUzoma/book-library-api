// internal/services/book_service_test.go
package services

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/nueluzoma/book-library-api/internal/domain"
	"github.com/nueluzoma/book-library-api/internal/dto"
	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
	"github.com/nueluzoma/book-library-api/internal/testutils"
	"github.com/nueluzoma/book-library-api/mocks"
)

func TestBookService_GetBookByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush()

	service := NewBookService(mockBookRepo, mockAuthorRepo, mockCacheService)

	tests := []struct {
		name           string
		bookID         uint
		setupMocks     func()
		expectedResult *domain.Book
		expectedError  error
	}{
		{
			name:   "successful book retrieval",
			bookID: 1,
			setupMocks: func() {
				expectedBook := testutils.CreateTestBook()
				mockBookRepo.EXPECT().
					GetByID(uint(1)).
					Return(expectedBook, nil)
			},
			expectedResult: testutils.CreateTestBook(),
			expectedError:  nil,
		},
		{
			name:   "book not found",
			bookID: 999,
			setupMocks: func() {
				mockBookRepo.EXPECT().
					GetByID(uint(999)).
					Return(nil, gorm.ErrRecordNotFound)
			},
			expectedResult: nil,
			expectedError:  serviceerrors.ErrBookNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			result, err := service.GetBookByID(tt.bookID)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResult, result)
			}
		})
	}
}

func TestBookService_CreateBook(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush()

	service := NewBookService(mockBookRepo, mockAuthorRepo, mockCacheService)

	tests := []struct {
		name           string
		request        *dto.CreateBookRequest
		setupMocks     func()
		expectedResult *domain.Book
		expectedError  error
	}{
		{
			name: "successful book creation",
			request: &dto.CreateBookRequest{
				Title:           "New Book",
				ISBN:            "978-0123456789",
				PublicationYear: 2023,
				Genre:           "Fiction",
				AuthorID:        1,
			},
			setupMocks: func() {
				// Author exists
				mockAuthorRepo.EXPECT().
					Exists(uint(1)).
					Return(true, nil)

				// ISBN doesn't exist
				mockBookRepo.EXPECT().
					ExistsByISBN("978-0123456789").
					Return(false, nil)

				// Create book
				mockBookRepo.EXPECT().
					Create(gomock.Any()).
					DoAndReturn(func(book *domain.Book) error {
						book.ID = 1 // Simulate database assigning ID
						return nil
					})

				// Get created book
				expectedBook := &domain.Book{
					ID:              1,
					Title:           "New Book",
					ISBN:            "978-0123456789",
					PublicationYear: 2023,
					Genre:           "Fiction",
					AuthorID:        1,
				}
				mockBookRepo.EXPECT().
					GetByID(uint(1)).
					Return(expectedBook, nil)
			},
			expectedResult: &domain.Book{
				ID:              1,
				Title:           "New Book",
				ISBN:            "978-0123456789",
				PublicationYear: 2023,
				Genre:           "Fiction",
				AuthorID:        1,
			},
			expectedError: nil,
		},
		{
			name: "author not found",
			request: &dto.CreateBookRequest{
				Title:           "New Book",
				ISBN:            "978-0123456789",
				PublicationYear: 2023,
				Genre:           "Fiction",
				AuthorID:        999,
			},
			setupMocks: func() {
				mockAuthorRepo.EXPECT().
					Exists(uint(999)).
					Return(false, nil)
			},
			expectedResult: nil,
			expectedError:  serviceerrors.ErrAuthorNotFound,
		},
		{
			name: "ISBN already exists",
			request: &dto.CreateBookRequest{
				Title:           "New Book",
				ISBN:            "978-0123456789",
				PublicationYear: 2023,
				Genre:           "Fiction",
				AuthorID:        1,
			},
			setupMocks: func() {
				mockAuthorRepo.EXPECT().
					Exists(uint(1)).
					Return(true, nil)

				mockBookRepo.EXPECT().
					ExistsByISBN("978-0123456789").
					Return(true, nil)
			},
			expectedResult: nil,
			expectedError:  serviceerrors.ErrISBNAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			result, err := service.CreateBook(tt.request)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResult.Title, result.Title)
				assert.Equal(t, tt.expectedResult.ISBN, result.ISBN)
				assert.Equal(t, tt.expectedResult.AuthorID, result.AuthorID)
			}
		})
	}
}

func TestBookService_GetBooks_WithCache(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush()

	service := NewBookService(mockBookRepo, mockAuthorRepo, mockCacheService)

	pagination := &dto.PaginationQuery{Page: 1, PageSize: 10}

	t.Run("cache miss - fetch from database", func(t *testing.T) {
		books := []domain.Book{*testutils.CreateTestBook()}

		mockBookRepo.EXPECT().
			GetAll(0, 10).
			Return(books, int64(1), nil)

		result, err := service.GetBooks(pagination)

		require.NoError(t, err)
		assert.Equal(t, 1, len(result.Data.([]domain.Book)))
		assert.Equal(t, int64(1), result.TotalCount)
		assert.Equal(t, 1, result.TotalPages)
	})

	t.Run("cache hit - return cached result", func(t *testing.T) {
		// Second call should hit cache, no database call expected
		result, err := service.GetBooks(pagination)

		require.NoError(t, err)
		assert.Equal(t, 1, len(result.Data.([]domain.Book)))
	})
}