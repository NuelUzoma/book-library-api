package routes

import (
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
    _ "github.com/nueluzoma/book-library-api/internal/docs"

	"github.com/nueluzoma/book-library-api/internal/config"
	"github.com/nueluzoma/book-library-api/internal/handlers"
	"github.com/nueluzoma/book-library-api/internal/middleware"
)

// SetupRouter configures all routes and middleware
func SetupRouter(
    cfg *config.Config,
    authHandler *handlers.AuthHandler,
    bookHandler *handlers.BookHandler,
    authorHandler *handlers.AuthorHandler,
) *gin.Engine {
    router := gin.New()

    // Global middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(middleware.RequestLogger())
    router.Use(middleware.CORS())
    router.Use(middleware.Security())
    router.Use(middleware.RateLimiter())

    // Health check
    router.GET("/api/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "healthy"})
    })

    // Swagger
    router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    // Public auth routes
    registerAuthRoutes(router, authHandler)

    // Protected routes (JWT required)
    protected := router.Group("/api")
    protected.Use(middleware.AuthMiddleware(cfg))
    {
		// registerProtectedAuthRoutes(protected, authHandler)
        registerBookRoutes(protected, bookHandler)
        registerAuthorRoutes(protected, authorHandler)
        registerAdminRoutes(protected, authHandler)
    }

    return router
}

// ------------------------
// Route registration by module
// ------------------------

func registerAuthRoutes(r *gin.Engine, authHandler *handlers.AuthHandler) {
    auth := r.Group("/api/auth")
    
	auth.POST("/register", authHandler.Register)
    auth.POST("/login", authHandler.Login)
}

// func registerProtectedAuthRoutes(rg *gin.RouterGroup, authHandler *handlers.AuthHandler) {
// 	auth := rg.Group("/auth")
	
// 	// Requires a valid JWT token
// 	auth.POST("/logout", authHandler.Logout)
// }

func registerAdminRoutes(rg *gin.RouterGroup, authHandler *handlers.AuthHandler) {
    admin := rg.Group("/admin")
	
	admin.Use(middleware.AdminOnly())
	{
		admin.PUT("/users/:id/role", authHandler.ChangeRole)
	}
}

func registerBookRoutes(rg *gin.RouterGroup, bookHandler *handlers.BookHandler) {
    books := rg.Group("/books")
	
	// Public authenticated operations
    books.GET("", bookHandler.GetBooks)
    books.GET("/:id", bookHandler.GetBookByID)
    books.GET("/search", bookHandler.SearchBooks)

	// Admin-only authenticated operations
	books.Use(middleware.AdminOnly())
	{
		books.POST("", bookHandler.CreateBook)
    	books.PUT("/:id", bookHandler.UpdateBook)
    	books.DELETE("/:id", bookHandler.DeleteBook)
	}
}

func registerAuthorRoutes(rg *gin.RouterGroup, authorHandler *handlers.AuthorHandler) {
    authors := rg.Group("/authors")
	
	// Public authenticated operations
    authors.GET("", authorHandler.GetAuthors)
    authors.GET("/:id", authorHandler.GetAuthorByID)
    authors.GET("/:id/books", authorHandler.GetBooksByAuthor)

	// Admin-only authenticated operations
	authors.Use(middleware.AdminOnly())
	{

		authors.POST("", authorHandler.CreateAuthor)
		authors.PUT("/:id", authorHandler.UpdateAuthor)
		authors.DELETE("/:id", authorHandler.DeleteAuthor)
	}
}
