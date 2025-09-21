-- Database initialization script
-- This script sets up the initial database configuration

-- Create extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create indexes for better performance
-- Note: GORM will create the basic indexes, but we can add additional ones for optimization

-- These will be created after GORM migration, so we check if tables exist first
DO $$
BEGIN
    -- Index for book search by title (case-insensitive)
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'books') THEN
        CREATE INDEX IF NOT EXISTS idx_books_title_lower ON books(LOWER(title));
        CREATE INDEX IF NOT EXISTS idx_books_genre_lower ON books(LOWER(genre));
        CREATE INDEX IF NOT EXISTS idx_books_publication_year ON books(publication_year);
    END IF;

    -- Index for author search by name (case-insensitive)
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'authors') THEN
        CREATE INDEX IF NOT EXISTS idx_authors_name_lower ON authors(LOWER(name));
        CREATE INDEX IF NOT EXISTS idx_authors_birth_year ON authors(birth_year);
    END IF;
END
$$;