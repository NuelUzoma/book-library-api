package database

import (
	"os"
	"log"

	"gorm.io/gorm"
)

// SeedIfDev runs seed SQL only if ENVIRONMENT=development and tables are empty
func SeedIfDev(db *gorm.DB, filepath string, env string) {
	if env != "development" {
		log.Println("Skipping seed: environment is not development")
		return
	}

	// var count int64
	var authorCount, bookCount int64
	
	db.Table("authors").Count(&authorCount)
	db.Table("books").Count(&bookCount)
	
	if authorCount > 0 || bookCount > 0 {
		log.Println("Skipping seed: authors or books already exist")
		return
	}

	content, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatalf("failed to read seed file: %v", err)
	}

	if err := db.Exec(string(content)).Error; err != nil {
		log.Fatalf("failed to execute seed file: %v", err)
	}

	log.Println("Seed data inserted successfully (development only)")
}
