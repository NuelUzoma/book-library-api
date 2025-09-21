-- Sample data for Book Library API
-- This script populates the database with sample authors and books

-- Reset tables before seeding
TRUNCATE TABLE books RESTART IDENTITY CASCADE;
TRUNCATE TABLE authors RESTART IDENTITY CASCADE;

-- Insert sample authors
INSERT INTO authors (name, biography, birth_year, created_at, updated_at) VALUES
('J.K. Rowling', 'British author, philanthropist, screenwriter, and film producer best known for writing the Harry Potter fantasy series.', 1965, NOW(), NOW()),
('George Orwell', 'English novelist, essayist, journalist, and critic whose work is marked by lucid prose, awareness of social injustice, opposition to totalitarianism, and outspoken support of democratic socialism.', 1903, NOW(), NOW()),
('Jane Austen', 'English novelist known primarily for her six major novels, which interpret, critique and comment upon the British landed gentry at the end of the 18th century.', 1775, NOW(), NOW()),
('Agatha Christie', 'English writer known for her sixty-six detective novels and fourteen short story collections, particularly those revolving around fictional detectives Hercule Poirot and Miss Marple.', 1890, NOW(), NOW()),
('Stephen King', 'American author of horror, supernatural fiction, suspense, crime, science-fiction, and fantasy novels.', 1947, NOW(), NOW()),
('Harper Lee', 'American novelist widely known for To Kill a Mockingbird, published in 1960, which won the 1961 Pulitzer Prize for Fiction.', 1926, NOW(), NOW()),
('F. Scott Fitzgerald', 'American novelist, essayist, short story writer, and screenwriter. He was best known for his novels depicting the flamboyance and excess of the Jazz Age.', 1896, NOW(), NOW()),
('Ernest Hemingway', 'American novelist, short-story writer, journalist, and sportsman. His economical and understated style had a strong influence on 20th-century fiction.', 1899, NOW(), NOW()),
('Mark Twain', 'American writer, humorist, entrepreneur, publisher, and lecturer. He was lauded as the "greatest humorist the United States has produced."', 1835, NOW(), NOW()),
('Leo Tolstoy', 'Russian writer who is regarded as one of the greatest authors of all time. He received nominations for the Nobel Prize in Literature every year from 1902 to 1906.', 1828, NOW(), NOW());

-- Insert sample books
INSERT INTO books (title, isbn, publication_year, genre, author_id, created_at, updated_at) VALUES
-- J.K. Rowling books
('Harry Potter and the Philosopher''s Stone', '978-0747532699', 1997, 'Fantasy', 1, NOW(), NOW()),
('Harry Potter and the Chamber of Secrets', '978-0747538493', 1998, 'Fantasy', 1, NOW(), NOW()),
('Harry Potter and the Prisoner of Azkaban', '978-0747546290', 1999, 'Fantasy', 1, NOW(), NOW()),
('Harry Potter and the Goblet of Fire', '978-0747551003', 2000, 'Fantasy', 1, NOW(), NOW()),

-- George Orwell books
('1984', '978-0452284234', 1949, 'Dystopian Fiction', 2, NOW(), NOW()),
('Animal Farm', '978-0451526342', 1945, 'Political Satire', 2, NOW(), NOW()),
('Homage to Catalonia', '978-0156421171', 1938, 'Memoir', 2, NOW(), NOW()),

-- Jane Austen books
('Pride and Prejudice', '978-0141439518', 1813, 'Romance', 3, NOW(), NOW()),
('Sense and Sensibility', '978-0141439662', 1811, 'Romance', 3, NOW(), NOW()),
('Emma', '978-0141439587', 1815, 'Romance', 3, NOW(), NOW()),
('Mansfield Park', '978-0141439808', 1814, 'Romance', 3, NOW(), NOW()),

-- Agatha Christie books
('Murder on the Orient Express', '978-0062693662', 1934, 'Mystery', 4, NOW(), NOW()),
('The Murder of Roger Ackroyd', '978-0062073556', 1926, 'Mystery', 4, NOW(), NOW()),
('And Then There Were None', '978-0062073488', 1939, 'Mystery', 4, NOW(), NOW()),

-- Stephen King books
('The Shining', '978-0307743657', 1977, 'Horror', 5, NOW(), NOW()),
('It', '978-1501142970', 1986, 'Horror', 5, NOW(), NOW()),
('The Stand', '978-0307743688', 1978, 'Horror', 5, NOW(), NOW()),
('Carrie', '978-0307743664', 1974, 'Horror', 5, NOW(), NOW()),

-- Harper Lee books
('To Kill a Mockingbird', '978-0061120084', 1960, 'Literary Fiction', 6, NOW(), NOW()),
('Go Set a Watchman', '978-0062409850', 2015, 'Literary Fiction', 6, NOW(), NOW()),

-- F. Scott Fitzgerald books
('The Great Gatsby', '978-0743273565', 1925, 'Literary Fiction', 7, NOW(), NOW()),
('This Side of Paradise', '978-0486411095', 1920, 'Literary Fiction', 7, NOW(), NOW()),
('Tender Is the Night', '978-0684801544', 1934, 'Literary Fiction', 7, NOW(), NOW()),

-- Ernest Hemingway books
('The Old Man and the Sea', '978-0684801223', 1952, 'Literary Fiction', 8, NOW(), NOW()),
('A Farewell to Arms', '978-0684801469', 1929, 'War Fiction', 8, NOW(), NOW()),
('For Whom the Bell Tolls', '978-0684803357', 1940, 'War Fiction', 8, NOW(), NOW()),

-- Mark Twain books
('The Adventures of Tom Sawyer', '978-0486400778', 1876, 'Adventure', 9, NOW(), NOW()),
('Adventures of Huckleberry Finn', '978-0486280615', 1884, 'Adventure', 9, NOW(), NOW()),
('The Prince and the Pauper', '978-0140436693', 1881, 'Adventure', 9, NOW(), NOW()),

-- Leo Tolstoy books
('War and Peace', '978-0199232765', 1869, 'Historical Fiction', 10, NOW(), NOW()),
('Anna Karenina', '978-0199232758', 1877, 'Literary Fiction', 10, NOW(), NOW()),
('The Death of Ivan Ilyich', '978-0679724733', 1886, 'Philosophical Fiction', 10, NOW(), NOW());

-- Display inserted data count
SELECT 'Authors inserted: ' || COUNT(*) FROM authors;
SELECT 'Books inserted: ' || COUNT(*) FROM books;