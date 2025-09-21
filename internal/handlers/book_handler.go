package handlers


import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/nueluzoma/book-library-api/internal/dto"
	"github.com/nueluzoma/book-library-api/internal/services"
	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
)

// ==========================
// BookHandler Endpoints with Swagger Docs
// ==========================

var validate = validator.New()

type BookHandler struct {
	bookService *services.BookService
}

func NewBookHandler(bookService *services.BookService) *BookHandler {
	return &BookHandler{bookService: bookService}
}

// GetBooks godoc
// @Summary      List books
// @Description  Get all books with pagination
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        page      query     int  false  "Page number"
// @Param        page_size query     int  false  "Page size"
// @Success      200  {object}  dto.PaginatedResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Router       /books [get]
func (h *BookHandler) GetBooks(c *gin.Context) {
	var pagination dto.PaginationQuery
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid pagination parameters"})
		return
	}

	result, err := h.bookService.GetBooks(&pagination)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetBookByID godoc
// @Summary      Get book by ID
// @Description  Retrieves a single book by its ID
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Book ID"
// @Success      200  {object}  domain.Book
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /books/{id} [get]
func (h *BookHandler) GetBookByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid book ID"})
		return
	}

	book, err := h.bookService.GetBookByID(uint(id))
	if err != nil {
		switch err {
		case serviceerrors.ErrBookNotFound:
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Book not found"})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, book)
}

// CreateBook godoc
// @Summary      Create a new book
// @Description  Creates a new book record
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        book  body      dto.CreateBookRequest  true  "Create Book Request"
// @Success      201   {object}  dto.SuccessResponse{data=domain.Book}
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      409   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /books [post]
func (h *BookHandler) CreateBook(c *gin.Context) {
	var req dto.CreateBookRequest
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

	book, err := h.bookService.CreateBook(&req)
	if err != nil {
		switch err {
		case serviceerrors.ErrAuthorNotFound:
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Author not found"})
		case serviceerrors.ErrISBNAlreadyExists:
			c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "Book with this ISBN already exists"})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{Message: "Book created successfully", Data: book})
}

// UpdateBook godoc
// @Summary      Update a book
// @Description  Updates an existing book by ID
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id    path      int                    true  "Book ID"
// @Param        book  body      dto.UpdateBookRequest  true  "Update Book Request"
// @Success      200   {object}  dto.SuccessResponse{data=domain.Book}
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      404   {object}  dto.ErrorResponse
// @Failure      409   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /books/{id} [put]
func (h *BookHandler) UpdateBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid book ID"})
		return
	}

	var req dto.UpdateBookRequest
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

	book, err := h.bookService.UpdateBook(uint(id), &req)
	if err != nil {
		switch err {
		case serviceerrors.ErrBookNotFound:
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Book not found"})
		case serviceerrors.ErrAuthorNotFound:
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Author not found"})
		case serviceerrors.ErrISBNAlreadyExists:
			c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "Book with this ISBN already exists"})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{Message: "Book updated successfully", Data: book})
}

// DeleteBook godoc
// @Summary      Delete a book
// @Description  Deletes a book by its ID
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Book ID"
// @Success      200  {object}  dto.SuccessResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /books/{id} [delete]
func (h *BookHandler) DeleteBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid book ID"})
		return
	}

	if err := h.bookService.DeleteBook(uint(id)); err != nil {
		if err == serviceerrors.ErrBookNotFound {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Book not found"})
		} else {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{Message: "Book deleted successfully"})
}

// SearchBooks godoc
// @Summary      Search books
// @Description  Searches for books by title, author, or genre
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        q         query     string  true   "Search query"
// @Param        page      query     int     false  "Page number"
// @Param        page_size query     int     false  "Page size"
// @Success      200       {object}  dto.PaginatedResponse{data=[]domain.Book}
// @Failure      400       {object}  dto.ErrorResponse
// @Failure      500       {object}  dto.ErrorResponse
// @Router       /books/search [get]
func (h *BookHandler) SearchBooks(c *gin.Context) {
	var searchQuery dto.SearchQuery
	if err := c.ShouldBindQuery(&searchQuery); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid search parameters"})
		return
	}

	if err := validate.Struct(&searchQuery); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Validation failed",
			Details: mapValidationErrors(err),
		})
		return
	}

	result, err := h.bookService.SearchBooks(&searchQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}