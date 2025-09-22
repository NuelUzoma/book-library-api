package testutils

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nueluzoma/book-library-api/internal/config"
	"github.com/nueluzoma/book-library-api/internal/domain"
)

// TestConfig creates a test configuration
func TestConfig() *config.Config {
	return &config.Config{
		Port:        "8080",
		DatabaseURL: "test-db-url",
		JWTSecret:   "test-jwt-secret-key-for-testing-purposes-only",
		Environment: "test",
	}
}

// CreateTestGinContext creates a test Gin context
func CreateTestGinContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	return ctx, recorder
}

// CreateJSONRequest creates a JSON request for testing
func CreateJSONRequest(method, url string, body interface{}) *http.Request {
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, url, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// CreateTestJWT creates a test JWT token
func CreateTestJWT(userID uint, role string, secret string) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"email":   "test@example.com",
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})

	tokenString, _ := token.SignedString([]byte(secret))
	return tokenString
}

// AddAuthHeader adds authorization header to request
func AddAuthHeader(req *http.Request, token string) {
	req.Header.Set("Authorization", "Bearer "+token)
}

// AssertJSONResponse asserts JSON response
func AssertJSONResponse(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int, expectedBody interface{}) {
	assert.Equal(t, expectedStatus, recorder.Code)
	
	if expectedBody != nil {
		var actualBody interface{}
		err := json.Unmarshal(recorder.Body.Bytes(), &actualBody)
		require.NoError(t, err)
		
		expectedJSON, _ := json.Marshal(expectedBody)
		actualJSON, _ := json.Marshal(actualBody)
		assert.JSONEq(t, string(expectedJSON), string(actualJSON))
	}
}

// CreateTestUser creates a test user
func CreateTestUser() *domain.User {
	return &domain.User{
		ID:       1,
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "hashed_password",
		Role:     "user",
	}
}

// CreateTestBook creates a test book
func CreateTestBook() *domain.Book {
	return &domain.Book{
		ID:              1,
		Title:           "Test Book",
		ISBN:            "978-0123456789",
		PublicationYear: 2023,
		Genre:           "Fiction",
		AuthorID:        1,
		Author:          *CreateTestAuthor(),
	}
}

// CreateTestAuthor creates a test author
func CreateTestAuthor() *domain.Author {
	return &domain.Author{
		ID:        1,
		Name:      "Test Author",
		Biography: "Test biography",
		BirthYear: 1970,
	}
}