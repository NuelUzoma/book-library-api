# Book Library REST API

A comprehensive RESTful API for managing a book library system built with **Go**, **Gin framework**, and **PostgreSQL**.  
Implements **Clean Architecture**, **JWT Authentication**, **Caching**, **Unit Tests** and **Migrations**.

---

## Features

- **Complete CRUD operations** for books and authors
- **Advanced search functionality** by title, author, or genre
- **Pagination support** for all list endpoints
- **User authentication** with JWT (register/login/protected routes)
- **Caching** with `go-cache` for frequently accessed queries
- **Rate limiting** to prevent API abuse
- **CORS support** for cross-origin requests
- **Database migrations** with `golang-migrate`
- **Sample seed data** for development
- **Swagger docs** for API documentation
- **Comprehensive error handling** with appropriate HTTP status codes
- **Unit Testing** with **Go's testing framework** along with **GoMock** for mocking interfaces.
- **Clean architecture** with separation of concerns

---

## Tech Stack

- **Backend**: Go 1.21+
- **Framework**: Gin Web Framework
- **Database**: PostgreSQL 15+
- **ORM**: GORM v2
- **Caching**: [go-cache](https://github.com/patrickmn/go-cache)
- **Migrations**: [golang-migrate](https://github.com/golang-migrate/migrate)
- **Validation**: go-playground/validator
- **Auth**: JWT (golang-jwt v5)

---

## Project Structure

```
book-library-api/
├── cmd/
│ └── api/
│   └── main.go # Application entry point
├── db/
│ └── migrations/
│ └── seeds/
├── internal/
│ ├── config/ # App configuration
│ ├── constants/ # Service errors constants
│ ├── docs/ # Swagger docs configuration
│ ├── domain/ # Core domain models
│ ├── dto/ # Request/response DTOs
│ ├── handlers/ # HTTP handlers (controllers)
│ ├── middleware/ # Middlewares (auth, cors, rate-limit, etc.)
│ ├── repository/ # Data access layer (DB repositories)
│ ├── routes/ # Route definitions
│ ├── services/ # Business logic layer
│ └── validation/ # Request validation
├── pkg/
│ └── database/ # DB connection and migration logic
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher

### Option 2: Local Development

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd book-library-api
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up PostgreSQL database**
   ```bash
   createdb book_library
   ```

4. **Create environment file**
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

5. **Run the application**
   ```bash
   go run .\cmd\api\main.go
   ```


## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | `postgres://book_user:book_password@localhost:5432/book_library?sslmode=disable` |
| `PORT` | Server port | `8080` |
| `ENVIRONMENT` | Environment (development/production) | `development` |
| `JWT_SECRET` | JWT secret key (for future auth) | `your-super-secret-jwt-key` |

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/auth/register` | Register a user |
| POST | `/api/auth/login` | Login user (returns JWT) |

### Books

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/books` | Get all books (paginated, cached) |
| GET | `/api/books/:id` | Get book by ID (cached) |
| POST | `/api/books` | Create a new book (protected) |
| PUT | `/api/books/:id` | Update a book (protected) |
| DELETE | `/api/books/:id` | Delete a book (protected) |
| GET | `/api/books/search?q={query}` | Search books (cached) |

### Authors

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/authors` | Get all authors (paginated, cached) |
| GET | `/api/authors/:id` | Get author by ID (cached) |
| POST | `/api/authors` | Create a new author (protected) |
| PUT | `/api/authors/:id` | Update an author (protected) |
| DELETE | `/api/authors/:id` | Delete an author (protected) |
| GET | `/api/authors/:id/books` | Get books by author (cached) |

### Health Check

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | API health check |

## Caching

Implemented using [go-cache](https://github.com/patrickmn/go-cache):

### Books
- Cached:
  - `GetBooks`
  - `GetBookByID`
  - `SearchBooks`

### Authors
- Cached:
  - `GetAuthors`
  - `GetAuthorByID`
  - `GetBooksByAuthor`

### Cache Invalidation
- On **Create / Update / Delete** operations, caches are invalidated to ensure fresh data is always served.

### Example
```go
s.cacheService.SetBook(book.ID, createdBook, cache.DefaultExpiration)
```

## Error Handling

The API uses standard HTTP status codes to indicate the success or failure of a request:

- **200 OK** – Success  
- **201 Created** – Resource created  
- **400 Bad Request** – Invalid request  
- **404 Not Found** – Resource not found  
- **409 Conflict** – Duplicate (e.g., ISBN already exists)  
- **429 Too Many Requests** – Rate limit exceeded  
- **500 Internal Server Error** – Server error  

## Database Migrations

This project uses **[golang-migrate](https://github.com/golang-migrate/migrate)** for schema management.

### Install CLI
```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Create Migration
```bash
migrate create -ext sql -dir db/migrations -seq add_users_table
```

### Run Migrations
```bash
# Apply all migrations
migrate -database $DATABASE_URL -path migrations up

# Rollback last migration
migrate -database $DATABASE_URL -path migrations down 1

# Check version
migrate -database $DATABASE_URL -path migrations version
```

Migration files live in the db/migrations directory, with .up.sql for applying changes and .down.sql for rollback.


## API Usage Examples

### Create an Author

```bash
curl -X POST http://localhost:8080/api/authors \
  -H "Content-Type: application/json" \
  -d '{
    "name": "J.K. Rowling",
    "biography": "British author, best known for the Harry Potter series",
    "birth_year": 1965
  }'
```

### Create a Book

```bash
curl -X POST http://localhost:8080/api/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Harry Potter and the Philosopher'\''s Stone",
    "isbn": "978-0747532699",
    "publication_year": 1997,
    "genre": "Fantasy",
    "author_id": 1
  }'
```

### Get All Books (with pagination)

```bash
curl "http://localhost:8080/api/books?page=1&page_size=10"
```

### Search Books

```bash
curl "http://localhost:8080/api/books/search?q=Harry Potter&page=1&page_size=5"
```

### Get Books by Author

```bash
curl "http://localhost:8080/api/authors/1/books?page=1&page_size=10"
```

## Response Format

### Success Response

```json
{
  "message": "Book created successfully",
  "data": {
    "id": 1,
    "title": "Sample Book",
    "isbn": "978-1234567890",
    "publication_year": 2023,
    "genre": "Fiction",
    "author_id": 1,
    "author": {
      "id": 1,
      "name": "Sample Author",
      "biography": "Sample biography",
      "birth_year": 1980
    },
    "created_at": "2023-11-20T10:30:00Z",
    "updated_at": "2023-11-20T10:30:00Z"
  }
}
```

### Paginated Response

```json
{
  "data": [...],
  "page": 1,
  "page_size": 10,
  "total_count": 50,
  "total_pages": 5
}
```

### Error Response

```json
{
  "error": "Validation failed",
  "details": {
    "title": "This field is required",
    "isbn": "Invalid ISBN format"
  }
}
```

## Data Models

### Book

```json
{
  "id": 1,
  "title": "Book Title",
  "isbn": "978-1234567890",
  "publication_year": 2023,
  "genre": "Fiction",
  "author_id": 1,
  "author": {
    "id": 1,
    "name": "Author Name",
    "biography": "Author biography",
    "birth_year": 1980
  },
  "created_at": "2023-11-20T10:30:00Z",
  "updated_at": "2023-11-20T10:30:00Z"
}
```

### Author

```json
{
  "id": 1,
  "name": "Author Name",
  "biography": "Author biography",
  "birth_year": 1980,
  "created_at": "2023-11-20T10:30:00Z",
  "updated_at": "2023-11-20T10:30:00Z"
}
```

## Validation Rules

### User Validation

- **Name**: Required, 2–100 characters  
- **Email**: Must follow valid format, ≤254 chars, no invalid patterns (`..`, multiple `@`, etc.)  
- **Password**: Required, 8–128 characters *(extendable for strong rules)*  
- **Role**: Must be either `user` or `admin`  
- **Update Requests**: Supports partial updates; only provided fields are validated  
- Errors return consistent messages (e.g., `ErrInvalidEmail`, `ErrPasswordTooShort`)  

### Book Validation

- `title`: Required, 1-500 characters
- `isbn`: Required, valid ISBN format
- `publication_year`: Required, between 1000-2024
- `genre`: Required, 2-100 characters
- `author_id`: Required, must reference existing author

### Author Validation

- `name`: Required, 2-255 characters
- `biography`: Optional, text field
- `birth_year`: Optional, between 1000-2024

## Rate Limiting

The API implements rate limiting to prevent abuse:
- **100 requests per minute** per IP address
- Excess requests return `429 Too Many Requests`

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK` - Success
- `201 Created` - Resource created
- `400 Bad Request` - Invalid request data
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource conflict (e.g., duplicate ISBN)
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Server error

## Database Management

### Database Schema

The application automatically creates the following tables:
- `authors` - Author information
- `books` - Book information with foreign key to authors

## Testing

### Manual Testing

You can test the API using the provided examples above or tools like:
- cURL
- Postman
- Insomnia
- HTTPie

### Sample Data

To populate the database with sample data, run the application on development environment.

### Unit Tests

This project uses **Go's testing framework** along with **GoMock** for mocking interfaces.

#### Running Unit Tests

Run all tests with verbose output:

```bash
go test -v ./...
```

#### Generating Mocks

GoMock is used to generate mocks for the repository interfaces

```bash
go generate ./...
```

The generate.go file in internal/testutils contains directives like:

```go
//go:generate mockgen -destination=../../mocks/mock_repository.go -package=mocks github.com/nueluzoma/book-library-api/internal/repository IBookRepository,IAuthorRepository,IUserRepository
```

This creates mock_repository.go in the mocks folder.

## Documentation

Interactive API documentation is available via Swagger UI when running the application locally:

```
http://localhost:8080/swagger/index.html
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Support

For support or questions, please open an issue in the repository.