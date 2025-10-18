# Go Book API

A RESTful API built with Go, Gin framework, and GORM for managing books. This application provides CRUD operations for books with JWT authentication and PostgreSQL database integration.

## Table of Contents
- [Features](#features)
- [Technologies Used](#technologies-used)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Environment Variables](#environment-variables)
- [Running the Application](#running-the-application)
- [API Endpoints](#api-endpoints)
- [Authentication](#authentication)
- [Database](#database)
- [Testing](#testing)
- [Project Structure](#project-structure)
- [Contributing](#contributing)
- [License](#license)

## Features
- ✅ Full CRUD operations for books
- ✅ JWT-based authentication
- ✅ PostgreSQL database integration
- ✅ GORM for database operations
- ✅ Comprehensive error handling
- ✅ Unit tests for all API endpoints
- ✅ Environment-based configuration

## Technologies Used
- **Go** (1.25.2) - Programming language
- **Gin** (v1.11.0) - Web framework for Go
- **GORM** (v1.31.0) - ORM library for Go
- **PostgreSQL** - Primary database
- **JWT** (v5.3.0) - JSON Web Token authentication
- **godotenv** - Environment variable management

## Prerequisites
- Go 1.25.2 or higher
- PostgreSQL database server
- Git

## Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/marcosvinirocha/go_book_api.git
   cd go_book_api
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up PostgreSQL database**
   - Install and start your PostgreSQL server
   - Create a database for the application
   - Update your environment variables accordingly

## Environment Variables
Create a `.env` file in the root directory with the following variables:

```env
DB_URL="postgresql://username:password@localhost:5432/bookstore"
SECRET_TOKEN="your-super-secret-jwt-token"
```

- `DB_URL`: PostgreSQL connection string
- `SECRET_TOKEN`: Secret key for JWT token signing

## Running the Application

### Development
```bash
go run cmd/main.go
```

The server will start on `http://localhost:8080`

### Using Go commands
```bash
# Build the application
go build -o bin/server cmd/main.go

# Run the built binary
./bin/server
```

## API Endpoints

### Authentication
- `POST /token` - Generate JWT token

### Books (Protected routes, requires JWT token)
- `POST /book` - Create a new book
- `GET /books` - Get all books
- `GET /book/:id` - Get a specific book
- `PUT /book/:id` - Update a specific book
- `DELETE /book/:id` - Delete a specific book

### Request/Response Examples

#### Generate JWT Token
```json
POST /token
{
  "username": "admin",
  "password": "password"
}
```

Response:
```json
{
  "status": 200,
  "message": "Token generated successfully",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

#### Create Book
```json
POST /book
Headers: Authorization: <JWT_TOKEN>

{
  "title": "The Go Programming Language",
  "author": "Alan A. A. Donovan",
  "year": 2015
}
```

Response:
```json
{
  "status": 201,
  "message": "Book created successfully",
  "data": {
    "id": 1,
    "title": "The Go Programming Language",
    "author": "Alan A. A. Donovan",
    "year": 2015
  }
}
```

#### Get All Books
```json
GET /books
Headers: Authorization: <JWT_TOKEN>
```

Response:
```json
{
  "status": 200,
  "message": "Books retrieved successfully",
  "data": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      "author": "Alan A. A. Donovan",
      "year": 2015
    }
  ]
}
```

## Authentication
The API uses JWT (JSON Web Tokens) for authentication. All book-related endpoints require a valid JWT token in the `Authorization` header.

To obtain a JWT token, make a POST request to `/token` with the following credentials:
- Username: `admin`
- Password: `password`

Once you have a token, include it in the `Authorization` header for all protected endpoints:
```
Authorization: <JWT_TOKEN>
```

## Database
- **ORM**: GORM (v1.31.0)
- **Database**: PostgreSQL
- **Migration**: Automatic database migration with `AutoMigrate`

The Book model has the following structure:
```go
type Book struct {
    ID     uint   `json:"id" gorm:"primaryKey"`
    Title  string `json:"title"`
    Author string `json:"author"`
    Year   int    `json:"year"`
}
```

## Testing
Run the tests using the standard Go testing command:

```bash
go test ./tests/...
```

The project includes comprehensive tests for:
- JWT token generation
- Creating books
- Getting all books
- Getting a specific book
- Updating books
- Deleting books

The tests use SQLite in memory database to ensure isolation from the main database.

## Project Structure
```
go_book_api/
├── .env                    # Environment variables
├── go.mod                  # Go module definition
├── go.sum                  # Go module checksums
├── cmd/
│   └── main.go             # Application entry point
├── api/
│   ├── handlers.go         # HTTP request handlers
│   ├── middleware.go       # Authentication middleware
│   └── model.go            # Data models and response structure
└── tests/
    └── main_test.go        # Test suite
```

## Contributing
1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a pull request

## License
This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## API Response Format
All API responses follow the same JSON structure:
```json
{
  "status": 200,
  "message": "Success message",
  "data": {}
}
```

## Error Handling
The API handles various error cases gracefully:
- 400 Bad Request: Invalid input data
- 401 Unauthorized: Missing or invalid JWT token
- 404 Not Found: Resource not found
- 500 Internal Server Error: Server-side errors