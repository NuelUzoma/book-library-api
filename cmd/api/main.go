// @title           Book Library API
// @version         1.0
// @description     This is a book library management API with JWT authentication.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Emmanuel Madubuike
// @contact.email  emmanuelmadubuike.dev@gmail.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api
package main

import (
	"log"
	"github.com/joho/godotenv"

	"github.com/nueluzoma/book-library-api/internal/config"
	"github.com/nueluzoma/book-library-api/internal/domain"
	"github.com/nueluzoma/book-library-api/internal/handlers"
	"github.com/nueluzoma/book-library-api/internal/repository"
	"github.com/nueluzoma/book-library-api/internal/routes"
	"github.com/nueluzoma/book-library-api/internal/services"
	"github.com/nueluzoma/book-library-api/pkg/database"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate database tables
	if err := db.AutoMigrate(&domain.User{}, &domain.Author{}, &domain.Book{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Run seed in dev environment only
	database.SeedIfDev(db, "db/seeds/001_seed.sql", cfg.Environment)

	// Initialize repositories
	bookRepo := repository.NewBookRepository(db)
	authorRepo := repository.NewAuthorRepository(db)
	userRepo := repository.NewUserRepository(db)

	// Initialize services
	cacheService := services.NewCacheService()
	bookService := services.NewBookService(bookRepo, authorRepo, cacheService)
	authorService := services.NewAuthorService(authorRepo, bookRepo, cacheService)
	authService := services.NewAuthService(userRepo, cfg, cacheService)

	// Initialize handlers
	bookHandler := handlers.NewBookHandler(bookService)
	authorHandler := handlers.NewAuthorHandler(authorService)
	authHandler := handlers.NewAuthHandler(authService)

	// Router
	router := routes.SetupRouter(cfg, authHandler, bookHandler, authorHandler)

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}