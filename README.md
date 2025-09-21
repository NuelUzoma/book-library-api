# Book Library REST API

A comprehensive RESTful API for managing a book library system built with Go, Gin framework, and PostgreSQL.

## Features

- **Complete CRUD operations** for books and authors
- **Advanced search functionality** by title, author, or genre
- **Pagination support** for all list endpoints
- **Data validation** with proper error handling
- **Rate limiting** to prevent API abuse
- **CORS support** for cross-origin requests
- **Database migrations** with GORM
- **Docker containerization** for easy deployment
- **Comprehensive error handling** with appropriate HTTP status codes
- **Clean architecture** with separation of concerns

## Tech Stack

- **Backend**: Go 1.21, Gin Web Framework
- **Database**: PostgreSQL 15
- **ORM**: GORM v2
- **Containerization**: Docker & Docker Compose
- **Rate Limiting**: golang.org/x/time/rate
- **Validation**: go-playground/validator

## Project Structure

```
book-library/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go          # Configuration management
│   ├── handlers/
│   │   └── handlers.go        # HTTP request handlers
│   ├── middleware/
│   │   └── middleware.go      # Custom middleware
│   ├── models/
│   │   └── models.go          # Data models and DTOs
│   ├── repository/
│   │   └── repository.go      # Database access layer
│   └── services/
│       └── services.go        # Business logic layer
├── scripts/
│   ├── init.sql              # Database initialization
│   └── seed.sql              # Sample data
├── docker-compose.yml        # Docker compose configuration
├── Dockerfile               # Docker build configuration
├── go.mod                   # Go modules
├── go.sum                   # Go modules checksum
├── .env.example            # Environment variables example
└── README.md               # This file
```

## API Endpoints

### Books

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/books` | Get all books (paginated) |
| GET | `/api/books/:id` | Get book by ID |
| POST | `/api/books` | Create a new book |
| PUT | `/api/books/:id` | Update a book |
| DELETE | `/api/books/:id` | Delete a book |
| GET | `/api/books/search?q={query}` | Search books |

### Authors

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/authors` | Get all authors (paginated) |
| GET | `/api/authors/:id` | Get author by ID |
| POST | `/api/authors` | Create a new author |
| PUT | `/api/authors/:id` | Update an author |
| DELETE | `/api/authors/:id` | Delete an author |
| GET | `/api/authors/:id/books` | Get books by author |

### Health Check

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | API health check |

## Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher
- Docker & Docker Compose (optional)

### Option 1: Using Docker Compose

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd book-library
   ```

2. **Create environment file**
   ```bash
   cp .env.example .env
   ```

3. **Start the services**
   ```bash
   docker-compose up -d
   ```

4. **Verify the API is running**
   ```bash
   curl http://localhost:8080/api/health
   ```

### Option 2: Local Development

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd book-library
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
   go run main.go
   ```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | `postgres://book_user:book_password@localhost:5432/book_library?sslmode=disable` |
| `PORT` | Server port | `8080` |
| `ENVIRONMENT` | Environment (development/production) | `development` |
| `JWT_SECRET` | JWT secret key (for future auth) | `your-super-secret-jwt-key` |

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

### Using Docker Compose with PgAdmin

To access the database management interface:

```bash
docker-compose --profile admin up -d
```

Then visit `http://localhost:5050` and login with:
- Email: `admin@booklibrary.com`
- Password: `admin123`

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

## Production Deployment

### Environment Setup

1. Update environment variables for production
2. Use strong JWT secret
3. Configure proper database credentials
4. Set up SSL/TLS certificates
5. Configure reverse proxy (nginx/Apache)

### Docker Deployment

```bash
# Build production image
docker build -t book-library-api .

# Run with production environment
docker run -d \
  -p 8080:8080 \
  -e DATABASE_URL="your-production-db-url" \
  -e ENVIRONMENT="production" \
  -e JWT_SECRET="your-production-jwt-secret" \
  book-library-api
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