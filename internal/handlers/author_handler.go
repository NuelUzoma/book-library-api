package handlers


import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/nueluzoma/book-library-api/internal/dto"
	"github.com/nueluzoma/book-library-api/internal/services"
	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
)

// ==========================
// AuthorHandler Endpoints with Swagger Docs
// ==========================

type AuthorHandler struct {
	authorService *services.AuthorService
}

func NewAuthorHandler(authorService *services.AuthorService) *AuthorHandler {
	return &AuthorHandler{authorService: authorService}
}

// GetAuthors godoc
// @Summary      List authors
// @Description  Retrieves all authors with pagination
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        page      query     int  false  "Page number"
// @Param        page_size query     int  false  "Page size"
// @Success      200  {object}  dto.PaginatedResponse{data=[]domain.Author}
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /authors [get]
func (h *AuthorHandler) GetAuthors(c *gin.Context) {
	var pagination dto.PaginationQuery
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid pagination parameters"})
		return
	}

	result, err := h.authorService.GetAuthors(&pagination)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetAuthorByID godoc
// @Summary      Get author by ID
// @Description  Retrieves a single author by ID
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Author ID"
// @Success      200  {object}  domain.Author
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /authors/{id} [get]
func (h *AuthorHandler) GetAuthorByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid author ID"})
		return
	}

	author, err := h.authorService.GetAuthorByID(uint(id))
	if err != nil {
		if err == serviceerrors.ErrAuthorNotFound {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Author not found"})
		} else {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, author)
}

// CreateAuthor godoc
// @Summary      Create a new author
// @Description  Adds a new author to the system
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        author  body      dto.CreateAuthorRequest  true  "Create Author Request"
// @Success      201     {object}  dto.SuccessResponse{data=domain.Author}
// @Failure      400     {object}  dto.ErrorResponse
// @Failure      500     {object}  dto.ErrorResponse
// @Router       /authors [post]
func (h *AuthorHandler) CreateAuthor(c *gin.Context) {
	var req dto.CreateAuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request body"})
		return
	}

	if err := validate.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Validation failed",
			Details: mapValidationErrors(err),
		})
		return
	}

	author, err := h.authorService.CreateAuthor(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{Message: "Author created successfully", Data: author})
}

// UpdateAuthor godoc
// @Summary      Update an author
// @Description  Updates an existing author by ID
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id      path      int                       true  "Author ID"
// @Param        author  body      dto.UpdateAuthorRequest   true  "Update Author Request"
// @Success      200     {object}  dto.SuccessResponse{data=domain.Author}
// @Failure      400     {object}  dto.ErrorResponse
// @Failure      404     {object}  dto.ErrorResponse
// @Failure      500     {object}  dto.ErrorResponse
// @Router       /authors/{id} [put]
func (h *AuthorHandler) UpdateAuthor(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid author ID"})
		return
	}

	var req dto.UpdateAuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request body"})
		return
	}

	if err := validate.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Validation failed",
			Details: mapValidationErrors(err),
		})
		return
	}

	author, err := h.authorService.UpdateAuthor(uint(id), &req)
	if err != nil {
		if err == serviceerrors.ErrAuthorNotFound {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Author not found"})
		} else {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{Message: "Author updated successfully", Data: author})
}

// DeleteAuthor godoc
// @Summary      Delete an author
// @Description  Deletes an author by ID (only if no books are associated)
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Author ID"
// @Success      200  {object}  dto.SuccessResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      409  {object}  dto.ErrorResponse "Cannot delete author with existing books"
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /authors/{id} [delete]
func (h *AuthorHandler) DeleteAuthor(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid author ID"})
		return
	}

	if err := h.authorService.DeleteAuthor(uint(id)); err != nil {
		switch err {
		case serviceerrors.ErrAuthorNotFound:
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Author not found"})
		case serviceerrors.ErrAuthorHasBooks:
			c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "Cannot delete author with existing books"})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{Message: "Author deleted successfully"})
}

// GetBooksByAuthor godoc
// @Summary      List books by author
// @Description  Retrieves all books written by a specific author with pagination
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id        path      int  true  "Author ID"
// @Param        page      query     int  false  "Page number"
// @Param        page_size query     int  false  "Page size"
// @Success      200  {object}  dto.PaginatedResponse{data=[]domain.Book}
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /authors/{id}/books [get]
func (h *AuthorHandler) GetBooksByAuthor(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid author ID"})
		return
	}

	var pagination dto.PaginationQuery
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid pagination parameters"})
		return
	}

	result, err := h.authorService.GetBooksByAuthor(uint(id), &pagination)
	if err != nil {
		if err == serviceerrors.ErrAuthorNotFound {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Author not found"})
		} else {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, result)
}