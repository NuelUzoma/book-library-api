package services

import (
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/nueluzoma/book-library-api/internal/config"
	"github.com/nueluzoma/book-library-api/internal/constants"
	"github.com/nueluzoma/book-library-api/internal/domain"
	"github.com/nueluzoma/book-library-api/internal/dto"
	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
	"github.com/nueluzoma/book-library-api/internal/repository"
	"github.com/nueluzoma/book-library-api/internal/validation"
)

type AuthService struct {
	userRepo 		repository.IUserRepository // interface
	cfg      		*config.Config
	cacheService 	*CacheService
}

func NewAuthService(userRepo repository.IUserRepository, cfg *config.Config, cacheService *CacheService) *AuthService {
	return &AuthService{
		userRepo: 		userRepo,
		cfg:      		cfg,
		cacheService: 	cacheService,
	}
}

func (s *AuthService) Register(req *dto.RegisterRequest) (*domain.User, error) {
	// Validate input
	if err := validation.ValidateRegisterRequest(req.Name, req.Email, req.Password); err != nil {
		return nil, err
	}

	// Normalize email
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	
	// Check if user already exists by email (try cache first)
	if cachedUser, found := s.cacheService.GetUserByEmail(req.Email); found && cachedUser != nil {
		return nil, serviceerrors.ErrEmailAlreadyExists
	}

	// Check database if not in cache
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err == nil && existingUser != nil {
		// Cache the existing user for future checks
		s.cacheService.SetUserByEmail(req.Email, existingUser, constants.LongDuration)
		return nil, serviceerrors.ErrEmailAlreadyExists
	}

	// hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, serviceerrors.ErrInternalError
	}

	user := &domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
		Role:     "user",
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Cache the new user
	s.cacheService.SetUser(user.ID, user, constants.LongDuration)
	s.cacheService.SetUserByEmail(user.Email, user, constants.LongDuration)

	// Invalidate user pages cache since we added a new user
	s.cacheService.InvalidateUserPages()

	// Remove password from response
	// user.Password = ""

	return user, nil
}

func (s *AuthService) Login(req *dto.LoginRequest) (string, *domain.User, error) {
	// Validate input
	if err := validation.ValidateLoginRequest(req.Email, req.Password); err != nil {
		return "", nil, err
	}

	// Normalize email
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Try to get user from cache first
	var user *domain.User
	var err error
	
	if cachedUser, found := s.cacheService.GetUserByEmail(req.Email); found {
		user = cachedUser
	} else {
		// Not in cache, fetch from database
		user, err = s.userRepo.FindByEmail(req.Email)
		if err != nil {
			return "", nil, serviceerrors.ErrInvalidCredentials
		}
		
		// Cache the user for future requests
		s.cacheService.SetUser(user.ID, user, constants.LongDuration)
		s.cacheService.SetUserByEmail(user.Email, user, constants.LongDuration)
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		return "", nil, serviceerrors.ErrInvalidCredentials
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.cfg.JWTSecret)) // Here - HMAC requires it as bytes, not string...
	if err != nil {
		return "", nil, serviceerrors.ErrInternalError
	}

	// Clear password before returning
	userCopy := *user
	userCopy.Password = ""

	return tokenString, &userCopy, nil
}

// IsTokenBlacklisted checks if a token is blacklisted
func (s *AuthService) IsTokenBlacklisted(tokenString string) bool {
	return s.cacheService.IsTokenBlacklisted(tokenString)
}

// GetUserByID retrieves a user by ID with caching
func (s *AuthService) GetUserByID(id uint) (*domain.User, error) {
	// Try cache first
	if cachedUser, found := s.cacheService.GetUser(id); found {
		return cachedUser, nil
	}

	// Not in cache, fetch from database
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Cache the user
	s.cacheService.SetUser(user.ID, user, constants.LongDuration)
	s.cacheService.SetUserByEmail(user.Email, user, constants.LongDuration)

	return user, nil
}

// ChangeUserRole changes a user's role (admin only operation)
func (s *AuthService) ChangeUserRole(adminUserID, targetUserID uint, newRole string, requestingUserRole string) error {
	// Only admins can change roles
	if requestingUserRole != "admin" {
		return serviceerrors.ErrForbidden
	}

	// Validate role
	if err := validation.ValidateRole(newRole); err != nil {
		return err
	}

	// Normalize role
	newRole = strings.ToLower(strings.TrimSpace(newRole))

	// Get target user
	targetUser, err := s.GetUserByID(targetUserID)
	if err != nil {
		return err
	}

	// Prevent admins from changing their own role (safety measure)
	if adminUserID == targetUserID {
		return serviceerrors.ErrForbidden
	}

	// Update user role

	// Update user role using repository
	if err := s.userRepo.UpdateRole(targetUserID, newRole); err != nil {
		return err
	}

	// Reflect updated role in memory
	targetUser.Role = newRole
	// targetUser.Role = newRole
	// if err := s.userRepo.Update(targetUserID, targetUser); err != nil {
	// 	return err
	// }

	// Update caches
	s.cacheService.SetUser(targetUserID, targetUser, constants.LongDuration)
	s.cacheService.SetUserByEmail(targetUser.Email, targetUser, constants.LongDuration)
	s.cacheService.InvalidateUserPages()

	return nil
}

// ValidateToken validates and parses a JWT token
func (s *AuthService) ValidateToken(tokenString string) (*jwt.MapClaims, error) {
	// Check if token is blacklisted
	if s.IsTokenBlacklisted(tokenString) {
		return nil, serviceerrors.ErrTokenBlacklisted
	}

	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Make sure the signing method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, serviceerrors.ErrTokenInvalid
		}
		// Return the secret key as []byte
		return []byte(s.cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, serviceerrors.ErrTokenInvalid
	}

	// Check if token is valid
	if !token.Valid {
		return nil, serviceerrors.ErrTokenInvalid
	}

	// Extract claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		// Check expiration
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				return nil, serviceerrors.ErrTokenExpired
			}
		}
		return &claims, nil
	}

	return nil, serviceerrors.ErrTokenInvalid
}