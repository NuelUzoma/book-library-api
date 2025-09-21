package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nueluzoma/book-library-api/internal/dto"
	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
	"github.com/nueluzoma/book-library-api/internal/services"
)

// ==========================
// AuthHandler Endpoints with Swagger Docs
// ==========================

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// @Summary      Register a new user
// @Description  Creates a new user account with name, email, and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        user  body      dto.RegisterRequest  true  "User Registration Request"
// @Success      201   {object}  map[string]interface{} "User registered successfully"
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request format",
		})
		return
	}

	user, err := h.authService.Register(&req)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }
	if err != nil {
		status := http.StatusBadRequest
		
		// Map specific errors to appropriate status codes
		switch err {
		case serviceerrors.ErrEmailAlreadyExists:
			status = http.StatusConflict
		case serviceerrors.ErrInvalidEmail, serviceerrors.ErrPasswordTooShort, serviceerrors.ErrWeakPassword:
			status = http.StatusBadRequest
		case serviceerrors.ErrInternalError:
			status = http.StatusInternalServerError
		}

		c.JSON(status, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	// c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully", "user": user})
	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Message: "User registered successfully",
		Data:    user,
	})
}

// Login godoc
// @Summary      Login user
// @Description  Authenticate user and return JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Login request"
// @Success      200  {object}  dto.SuccessResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request format",
		})
		return
	}

	token, user, err := h.authService.Login(&req)
	if err != nil {
		status := http.StatusBadRequest
		
		switch err {
		case serviceerrors.ErrInvalidCredentials:
			status = http.StatusUnauthorized
		case serviceerrors.ErrInvalidEmail, serviceerrors.ErrInvalidPassword:
			status = http.StatusBadRequest
		}

		c.JSON(status, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.AuthResponse{
		Token: token,
		User:  user,
	})
}

// ChangeRole godoc
// @Summary      Change the role of a user
// @Description  Allows an authorized user to change another user's role. Only users with proper permissions can perform this action.
// @Tags         admin
// @Param        id    path      int                     true  "Target User ID"
// @Param        body  body      dto.ChangeRoleRequest   true  "Role change request"
// @Success      200   {object}  dto.SuccessResponse     "Role updated successfully"
// @Failure      400   {object}  dto.ErrorResponse       "Invalid user ID or request format"
// @Failure      401   {object}  dto.ErrorResponse       "Unauthorized"
// @Failure      403   {object}  dto.ErrorResponse       "Forbidden"
// @Failure      404   {object}  dto.ErrorResponse       "User not found"
// @Router       /admin/users/{id}/role [put]
func (h *AuthHandler) ChangeRole(c *gin.Context) {
	// Get requesting user details from context (set by auth middleware)
	requestingUserRole, roleExists := c.Get("role")
	requestingUserIDInterface, idExists := c.Get("user_id")
	
	if !roleExists || !idExists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "Unauthorized",
		})
		return
	}

	// Convert context values to proper types
	requestingUserRoleStr := requestingUserRole.(string)
	requestingUserID := uint(requestingUserIDInterface.(float64))

	// Get target user ID from URL parameter
	targetUserIDStr := c.Param("id")
	targetUserID, err := strconv.ParseUint(targetUserIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid user ID",
		})
		return
	}

	// Get role from request body
	var req dto.ChangeRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request format",
		})
		return
	}

	err = h.authService.ChangeUserRole(requestingUserID, uint(targetUserID), req.Role, requestingUserRoleStr)
	if err != nil {
		status := http.StatusBadRequest
		
		switch err {
		case serviceerrors.ErrForbidden:
			status = http.StatusForbidden
		case serviceerrors.ErrUserNotFound:
			status = http.StatusNotFound
		}

		c.JSON(status, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "User role updated successfully",
	})
}

// func (h *AuthHandler) Logout(c *gin.Context) {
// 	// Get token from header
// 	authHeader := c.GetHeader("Authorization")
// 	if authHeader == "" {
// 		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
// 			Error: "Authorization header required",
// 		})
// 		return
// 	}

// 	// Extract token from "Bearer <token>"
// 	tokenParts := strings.Split(authHeader, " ")
// 	if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
// 		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
// 			Error: "Invalid authorization header format",
// 		})
// 		return
// 	}

// 	tokenString := tokenParts[1]

// 	claims, err := h.authService.ValidateToken(tokenString)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
// 			Error: "Invalid token",
// 		})
// 		return
// 	}

// 	// Extract expiration time from claims and logout
// 	if exp, ok := (*claims)["exp"].(float64); ok {
// 		expiresAt := time.Unix(int64(exp), 0)
// 		h.authService.Logout(tokenString, expiresAt)
// 	}

// 	c.JSON(http.StatusOK, dto.SuccessResponse{
// 		Message: "Logged out successfully",
// 	})
// }
