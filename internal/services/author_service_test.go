// internal/services/author_service_test.go
package services

import (
	"errors"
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

func TestAuthorService_GetAuthorByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush() // Flush the cache

	service := NewAuthorService(mockAuthorRepo, mockBookRepo, mockCacheService)

	tests := []struct {
		name           string
		authorID       uint
		setupMocks     func() *domain.Author
		expectedResult *domain.Author
		expectedError  error
	}{
		{
			name:     "successful author retrieval",
			authorID: 1,
			setupMocks: func() *domain.Author {
				expectedAuthor := testutils.CreateTestAuthor()
				mockAuthorRepo.EXPECT().
					GetByID(uint(1)).
					Return(expectedAuthor, nil)
				return expectedAuthor
			},
			expectedResult: testutils.CreateTestAuthor(),
			expectedError: nil,
		},
		{
			name:     "author not found",
			authorID: 999,
			setupMocks: func() *domain.Author {
				mockAuthorRepo.EXPECT().
					GetByID(uint(999)).
					Return(nil, gorm.ErrRecordNotFound)
				return nil
			},
			expectedResult: nil,
			expectedError: serviceerrors.ErrAuthorNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			result, err := service.GetAuthorByID(tt.authorID)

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

func TestAuthorService_CreateAuthor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush() // Flush the cache

	service := NewAuthorService(mockAuthorRepo, mockBookRepo, mockCacheService)

	tests := []struct {
		name           string
		request        *dto.CreateAuthorRequest
		setupMocks     func()
		expectedResult *domain.Author
		expectedError  error
	}{
		{
			name: "successful author creation",
			request: &dto.CreateAuthorRequest{
				Name:      "New Author",
				Biography: "New biography",
				BirthYear: 1980,
			},
			setupMocks: func() {
				mockAuthorRepo.EXPECT().
					Create(gomock.Any()).
					DoAndReturn(func(author *domain.Author) error {
						author.ID = 1 // Simulate database assigning ID
						return nil
					})
			},
			expectedResult: &domain.Author{
				ID:        1,
				Name:      "New Author",
				Biography: "New biography",
				BirthYear: 1980,
			},
			expectedError: nil,
		},
		{
			name: "database error during creation",
			request: &dto.CreateAuthorRequest{
				Name:      "New Author",
				Biography: "New biography",
				BirthYear: 1980,
			},
			setupMocks: func() {
				mockAuthorRepo.EXPECT().
					Create(gomock.Any()).
					Return(errors.New("database error"))
			},
			expectedResult: nil,
			expectedError:  errors.New("database error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			result, err := service.CreateAuthor(tt.request)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tt.expectedResult.Name, result.Name)
				assert.Equal(t, tt.expectedResult.Biography, result.Biography)
				assert.Equal(t, tt.expectedResult.BirthYear, result.BirthYear)
			}
		})
	}
}

func TestAuthorService_UpdateAuthor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush() // Flush the cache

	service := NewAuthorService(mockAuthorRepo, mockBookRepo, mockCacheService)

	existingAuthor := testutils.CreateTestAuthor()
	
	tests := []struct {
		name           string
		authorID       uint
		request        *dto.UpdateAuthorRequest
		setupMocks     func()
		expectedResult *domain.Author
		expectedError  error
	}{
		{
			name:     "successful author update",
			authorID: 1,
			request: &dto.UpdateAuthorRequest{
				Name:      stringPtr("Updated Author"),
				Biography: stringPtr("Updated biography"),
				BirthYear: intPtr(1975),
			},
			setupMocks: func() {
				// Get existing author
				mockAuthorRepo.EXPECT().
					GetByID(uint(1)).
					Return(existingAuthor, nil)

				// Update author
				mockAuthorRepo.EXPECT().
					Update(uint(1), gomock.Any()).
					Return(nil)

				// Get updated author
				updatedAuthor := &domain.Author{
					ID:        1,
					Name:      "Updated Author",
					Biography: "Updated biography",
					BirthYear: 1975,
				}
				mockAuthorRepo.EXPECT().
					GetByID(uint(1)).
					Return(updatedAuthor, nil)
			},
			expectedResult: &domain.Author{
				ID:        1,
				Name:      "Updated Author",
				Biography: "Updated biography",
				BirthYear: 1975,
			},
			expectedError: nil,
		},
		{
			name:     "author not found",
			authorID: 999,
			request: &dto.UpdateAuthorRequest{
				Name: stringPtr("Updated Author"),
			},
			setupMocks: func() {
				mockAuthorRepo.EXPECT().
					GetByID(uint(999)).
					Return(nil, gorm.ErrRecordNotFound)
			},
			expectedResult: nil,
			expectedError:  serviceerrors.ErrAuthorNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			result, err := service.UpdateAuthor(tt.authorID, tt.request)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tt.expectedResult.Name, result.Name)
				assert.Equal(t, tt.expectedResult.Biography, result.Biography)
				assert.Equal(t, tt.expectedResult.BirthYear, result.BirthYear)
			}
		})
	}
}

func TestAuthorService_DeleteAuthor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush() // Flush the cache

	service := NewAuthorService(mockAuthorRepo, mockBookRepo, mockCacheService)

	existingAuthor := testutils.CreateTestAuthor()

	tests := []struct {
		name          string
		authorID      uint
		setupMocks    func()
		expectedError error
	}{
		{
			name:     "successful author deletion",
			authorID: 1,
			setupMocks: func() {
				// Check if author exists
				mockAuthorRepo.EXPECT().
					GetByID(uint(1)).
					Return(existingAuthor, nil)

				// Check if author has books
				mockAuthorRepo.EXPECT().
					HasBooks(uint(1)).
					Return(false, nil)

				// Delete author
				mockAuthorRepo.EXPECT().
					Delete(uint(1)).
					Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "author not found",
			authorID: 999,
			setupMocks: func() {
				mockAuthorRepo.EXPECT().
					GetByID(uint(999)).
					Return(nil, gorm.ErrRecordNotFound)
			},
			expectedError: serviceerrors.ErrAuthorNotFound,
		},
		{
			name:     "author has books - cannot delete",
			authorID: 1,
			setupMocks: func() {
				mockAuthorRepo.EXPECT().
					GetByID(uint(1)).
					Return(existingAuthor, nil)

				mockAuthorRepo.EXPECT().
					HasBooks(uint(1)).
					Return(true, nil)
			},
			expectedError: serviceerrors.ErrAuthorHasBooks,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			err := service.DeleteAuthor(tt.authorID)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAuthorService_GetAuthors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush()

	service := NewAuthorService(mockAuthorRepo, mockBookRepo, mockCacheService)

	pagination := &dto.PaginationQuery{Page: 1, PageSize: 10}

	t.Run("successful authors retrieval", func(t *testing.T) {
		// authors := []*domain.Author{testutils.CreateTestAuthor()}
		// Create slice of structs, not pointers
		authors := []domain.Author{*testutils.CreateTestAuthor()}

		mockAuthorRepo.EXPECT().
			GetAll(0, 10).
			Return(authors, int64(1), nil)

		result, err := service.GetAuthors(pagination)

		require.NoError(t, err)
		assert.Equal(t, 1, len(result.Data.([]domain.Author)))
		assert.Equal(t, int64(1), result.TotalCount)
		assert.Equal(t, 1, result.TotalPages)
		assert.Equal(t, 1, result.Page)
		assert.Equal(t, 10, result.PageSize)
	})
}

func TestAuthorService_GetBooksByAuthor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthorRepo := mocks.NewMockIAuthorRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush()

	service := NewAuthorService(mockAuthorRepo, mockBookRepo, mockCacheService)

	pagination := &dto.PaginationQuery{Page: 1, PageSize: 10}
	authorID := uint(1)

	t.Run("successful books by author retrieval", func(t *testing.T) {
		books := []domain.Book{*testutils.CreateTestBook()}

		// Author exists check (cache miss, then db hit)
		mockAuthorRepo.EXPECT().
			GetByID(authorID).
			Return(testutils.CreateTestAuthor(), nil)

		// Get books by author
		mockBookRepo.EXPECT().
			GetByAuthorID(authorID, 0, 10).
			Return(books, int64(1), nil)

		result, err := service.GetBooksByAuthor(authorID, pagination)

		require.NoError(t, err)
		assert.Equal(t, 1, len(result.Data.([]domain.Book)))
		assert.Equal(t, int64(1), result.TotalCount)
		assert.Equal(t, 1, result.TotalPages)
	})

	t.Run("author not found", func(t *testing.T) {
		mockAuthorRepo.EXPECT().
			GetByID(uint(999)).
			Return(nil, gorm.ErrRecordNotFound)

		result, err := service.GetBooksByAuthor(999, pagination)

		assert.Error(t, err)
		assert.Equal(t, serviceerrors.ErrAuthorNotFound, err)
		assert.Nil(t, result)
	})
}

// Helper functions for test data
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}