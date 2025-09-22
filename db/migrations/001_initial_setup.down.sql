-- Database initialization migration (DOWN)
-- This script rolls back the initial database configuration

-- Drop the indexes we created (if they exist)
DO $$
BEGIN
    -- Drop book indexes
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'books') THEN
        DROP INDEX IF EXISTS idx_books_title_lower;
        DROP INDEX IF EXISTS idx_books_genre_lower;
        DROP INDEX IF EXISTS idx_books_publication_year;
    END IF;

    -- Drop author indexes  
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'authors') THEN
        DROP INDEX IF EXISTS idx_authors_name_lower;
        DROP INDEX IF EXISTS idx_authors_birth_year;
    END IF;
END
$$;

-- Note: We don't drop the uuid-ossp extension as it might be used by other parts of the application
-- If you want to drop it, uncomment the line below:
-- DROP EXTENSION IF EXISTS "uuid-ossp";