// internal/services/auth_service_test.go
package services

import (
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/nueluzoma/book-library-api/internal/domain"
	"github.com/nueluzoma/book-library-api/internal/dto"
	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
	"github.com/nueluzoma/book-library-api/internal/testutils"
	"github.com/nueluzoma/book-library-api/mocks"
)

func TestAuthService_Register(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush()
	cfg := testutils.TestConfig()

	service := NewAuthService(mockUserRepo, cfg, mockCacheService)

	tests := []struct {
		name           string
		request        *dto.RegisterRequest
		setupMocks     func()
		expectedError  error
		validateResult func(t *testing.T, result *domain.User)
	}{
		{
			name: "successful registration",
			request: &dto.RegisterRequest{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "SecurePass123!",
			},
			setupMocks: func() {
				// Check if user exists (cache miss, then db miss)
				mockUserRepo.EXPECT().
					FindByEmail("john@example.com").
					Return(nil, errors.New("user not found"))

				// Create user
				mockUserRepo.EXPECT().
					Create(gomock.Any()).
					DoAndReturn(func(user *domain.User) error {
						user.ID = 1
						assert.Equal(t, "John Doe", user.Name)
						assert.Equal(t, "john@example.com", user.Email)
						assert.Equal(t, "user", user.Role)
						// Verify password is hashed
						assert.NotEqual(t, "SecurePass123!", user.Password)
						err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("SecurePass123!"))
						assert.NoError(t, err)

						user.Password = ""
						return nil
					})
			},
			expectedError: nil,
			validateResult: func(t *testing.T, result *domain.User) {
				assert.Equal(t, uint(1), result.ID)
				assert.Equal(t, "John Doe", result.Name)
				assert.Equal(t, "john@example.com", result.Email)
				assert.Equal(t, "user", result.Role)
				assert.Empty(t, result.Password) // Password should be cleared from response
			},
		},
		{
			name: "email already exists",
			request: &dto.RegisterRequest{
				Name:     "John Doe",
				Email:    "existing@example.com",
				Password: "SecurePass123!",
			},
			setupMocks: func() {
				existingUser := testutils.CreateTestUser()
				existingUser.Email = "existing@example.com"

				mockUserRepo.EXPECT().
					FindByEmail("existing@example.com").
					Return(existingUser, nil)
			},
			expectedError: serviceerrors.ErrEmailAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			result, err := service.Register(tt.request)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				if tt.validateResult != nil {
					tt.validateResult(t, result)
				}
			}
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush()
	cfg := testutils.TestConfig()

	service := NewAuthService(mockUserRepo, cfg, mockCacheService)

	// Create a user with hashed password
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("SecurePass123!"), bcrypt.DefaultCost)
	testUser := &domain.User{
		ID:       1,
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: string(hashedPassword),
		Role:     "user",
	}

	tests := []struct {
		name             string
		request          *dto.LoginRequest
		setupMocks       func()
		expectedError    error
		validateResponse func(t *testing.T, token string, user *domain.User)
	}{
		{
			name: "successful login",
			request: &dto.LoginRequest{
				Email:    "john@example.com",
				Password: "SecurePass123!",
			},
			setupMocks: func() {
				mockUserRepo.EXPECT().
					FindByEmail("john@example.com").
					Return(testUser, nil)
			},
			expectedError: nil,
			validateResponse: func(t *testing.T, token string, user *domain.User) {
				assert.NotEmpty(t, token)
				assert.Equal(t, uint(1), user.ID)
				assert.Equal(t, "john@example.com", user.Email)
				assert.Empty(t, user.Password) // Password should be cleared
			},
		},
		{
			name: "invalid email",
			request: &dto.LoginRequest{
				Email:    "nonexistent@example.com",
				Password: "SecurePass123!",
			},
			setupMocks: func() {
				mockUserRepo.EXPECT().
					FindByEmail("nonexistent@example.com").
					Return(nil, errors.New("user not found"))
			},
			expectedError: serviceerrors.ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			token, user, err := service.Login(tt.request)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
				assert.Empty(t, token)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				require.NotEmpty(t, token)
				require.NotNil(t, user)
				if tt.validateResponse != nil {
					tt.validateResponse(t, token, user)
				}
			}
		})
	}
}

func TestAuthService_ValidateToken(t *testing.T) {
	cfg := testutils.TestConfig()
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush() // Flush the cache
	
	service := &AuthService{
		cfg:          cfg,
		cacheService: mockCacheService,
	}

	t.Run("valid token", func(t *testing.T) {
		token := testutils.CreateTestJWT(1, "user", cfg.JWTSecret)

		claims, err := service.ValidateToken(token)

		assert.NoError(t, err)
		require.NotNil(t, claims)
		assert.Equal(t, float64(1), (*claims)["user_id"])
		assert.Equal(t, "user", (*claims)["role"])
	})

	t.Run("invalid token", func(t *testing.T) {
		claims, err := service.ValidateToken("invalid-token")

		assert.Error(t, err)
		assert.Equal(t, serviceerrors.ErrTokenInvalid, err)
		assert.Nil(t, claims)
	})

	t.Run("blacklisted token", func(t *testing.T) {
		token := testutils.CreateTestJWT(1, "user", cfg.JWTSecret)
		
		// Blacklist the token
		service.cacheService.BlacklistToken(token, time.Now().Add(time.Hour))

		claims, err := service.ValidateToken(token)

		assert.Error(t, err)
		assert.Equal(t, serviceerrors.ErrTokenBlacklisted, err)
		assert.Nil(t, claims)
	})
}

func TestAuthService_ChangeUserRole(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockCacheService := NewCacheService()
	mockCacheService.cache.Flush() // Flush the cache

	cfg := testutils.TestConfig()

	service := NewAuthService(mockUserRepo, cfg, mockCacheService)

	targetUser := testutils.CreateTestUser()
	targetUser.ID = 2
	targetUser.Role = "user"

	tests := []struct {
		name              string
		adminUserID       uint
		targetUserID      uint
		newRole           string
		requestingRole    string
		setupMocks        func()
		expectedError     error
	}{
		{
			name:           "successful role change",
			adminUserID:    1,
			targetUserID:   2,
			newRole:        "admin",
			requestingRole: "admin",
			setupMocks: func() {
				// Get target user
				mockUserRepo.EXPECT().
					GetByID(uint(2)).
					Return(targetUser, nil)

				// Update role
				mockUserRepo.EXPECT().
					UpdateRole(uint(2), "admin").
					Return(nil)
			},
			expectedError: nil,
		},
		{
			name:           "non-admin trying to change role",
			adminUserID:    1,
			targetUserID:   2,
			newRole:        "admin",
			requestingRole: "user",
			setupMocks:     func() {}, // No mocks needed
			expectedError:  serviceerrors.ErrForbidden,
		},
		{
			name:           "admin trying to change own role",
			adminUserID:    1,
			targetUserID:   1,
			newRole:        "user",
			requestingRole: "admin",
			setupMocks: func() {
				adminUser := testutils.CreateTestUser()
				adminUser.Role = "admin"
				mockUserRepo.EXPECT().
					GetByID(uint(1)).
					Return(adminUser, nil)
			},
			expectedError: serviceerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			err := service.ChangeUserRole(tt.adminUserID, tt.targetUserID, tt.newRole, tt.requestingRole)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}