# URL Shortener Backend

A RESTful API for URL shortening service built with Go, Gin framework, and MongoDB - similar to bit.ly.

## Features

- 🔐 **User Authentication** - JWT-based authentication with bcrypt password hashing
- ✂️ **URL Shortening** - Compact short codes for long URLs
- 🎯 **Custom Aliases** - Branded short URLs
- 📊 **Click Tracking** - Real-time analytics
- ⏰ **URL Expiration** - Time-based URL expiry
- 🔄 **Automatic Redirects** - Fast 301 redirects
- 💾 **MongoDB Persistence** - Scalable NoSQL storage
- 🔒 **Secure** - Password hashing, JWT tokens, auth middleware

## Tech Stack

- **Go** - Programming language
- **Gin** - Web framework
- **MongoDB** - Database
- **MongoDB Go Driver** - Database driver
- **Swagger** - API documentation
- **Logrus** - Structured logging

## Architecture

This project follows a **clean layered architecture** with clear separation of concerns:

- **Repository Layer** - Data access and database operations
- **Service Layer** - Business logic and domain rules
- **Controller Layer** - HTTP request handling
- **Dependency Injection** - Loose coupling and testability

## Project Structure

```
backend/
├── config/          # Database configuration
├── controllers/     # HTTP request handlers
│   ├── auth_controller.go
│   └── url_controller.go
├── di/              # Dependency injection container
├── docs/            # Swagger documentation (auto-generated)
├── logger/          # Structured logging setup
├── middleware/      # HTTP middleware (auth, etc.)
│   └── auth.go
├── models/          # Data models and DTOs
│   ├── user.go
│   └── url.go
├── repositories/    # Data access layer (interfaces + implementations)
│   ├── user_repository.go
│   └── url_repository.go
├── routes/          # API route definitions
├── services/        # Business logic layer (interfaces + implementations)
│   ├── auth_service.go
│   └── url_service.go
├── utils/           # Utility functions and helpers
│   ├── auth.go      # JWT & bcrypt utilities
│   └── shortcode.go
├── main.go          # Application entry point
├── .env.example     # Environment variables template
└── README.md
```

### Layer Responsibilities

**Repository Layer** (`repositories/`)
- Handles all database operations
- Implements data access interfaces
- Returns domain models
- No business logic

**Service Layer** (`services/`)
- Contains business logic
- Validates input data
- Coordinates between repositories
- Returns DTOs for controllers

**Controller Layer** (`controllers/`)
- Handles HTTP requests/responses
- Validates request payloads
- Calls service methods
- Returns appropriate status codes

**Dependency Injection** (`di/`)
- Wires up all dependencies
- Creates instances of repositories, services, and controllers
- Promotes loose coupling

## Prerequisites

- Go 1.21 or higher
- MongoDB 4.4 or higher

## Installation

1. Clone the repository
2. Navigate to the backend directory:
   ```bash
   cd backend
   ```

3. Install dependencies:
   ```bash
   go mod tidy
   ```

4. Create `.env` file from `.env.example`:
   ```bash
   cp .env.example .env
   ```

5. Update `.env` with your configuration:
   ```env
   PORT=8080
   BASE_URL=http://localhost:8080
   GIN_MODE=debug
   MONGODB_URI=mongodb://localhost:27017
   DB_NAME=urlshortener
   JWT_SECRET=your-secret-key-change-in-production
   LOG_LEVEL=info
   ```

6. Install Swagger CLI (for regenerating docs):
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   ```

## Running the Application

### Development Mode
```bash
go run main.go
```

### Production Build
```bash
# Build the application
go build -o bin/server.exe .

# Run the built executable
./bin/server.exe
```

The server will start on `http://localhost:8080`

### API Documentation

Once the server is running, access the Swagger UI documentation at:
```
http://localhost:8080/swagger/index.html
```

### Regenerate Swagger Docs

After modifying API endpoints or annotations:
```bash
swag init
```

## API Endpoints

### Authentication

#### Register
- **POST** `/api/auth/register`
- Body:
  ```json
  {
    "name": "John Doe",
    "email": "john@example.com",
    "password": "securepassword"
  }
  ```
- Response:
  ```json
  {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": "507f1f77bcf86cd799439011",
      "name": "John Doe",
      "email": "john@example.com"
    }
  }
  ```

#### Login
- **POST** `/api/auth/login`
- Body:
  ```json
  {
    "email": "john@example.com",
    "password": "securepassword"
  }
  ```
- Response: Same as register

#### Get Profile
- **GET** `/api/auth/profile`
- Headers: `Authorization: Bearer <token>`
- Response:
  ```json
  {
    "id": "507f1f77bcf86cd799439011",
    "name": "John Doe",
    "email": "john@example.com"
  }
  ```

### Health Check
- **GET** `/health` - Check server status

### URL Management

#### Create Short URL
- **POST** `/api/urls`
- Body:
  ```json
  {
    "original_url": "https://example.com/very/long/url",
    "custom_alias": "mylink",  // optional
    "expires_in": 24           // optional, in hours
  }
  ```
- Response:
  ```json
  {
    "id": "507f1f77bcf86cd799439011",
    "original_url": "https://example.com/very/long/url",
    "short_code": "mylink",
    "short_url": "http://localhost:8080/mylink",
    "clicks": 0,
    "created_at": "2024-01-15T10:30:00Z"
  }
  ```

### Get All URLs
- **GET** `/api/urls`
- Returns list of all shortened URLs

### Get URL Statistics
- **GET** `/api/urls/:shortCode/stats`
- Returns click statistics for a specific short URL

### Delete URL
- **DELETE** `/api/urls/:shortCode`
- Deletes a short URL

### Redirect to Original URL
- **GET** `/:shortCode`
- Redirects to the original URL and increments click count

## Examples

### Create a short URL:
```bash
curl -X POST http://localhost:8080/api/urls \
  -H "Content-Type: application/json" \
  -d '{
    "original_url": "https://www.example.com/very/long/url/path"
  }'
```

### Create with custom alias:
```bash
curl -X POST http://localhost:8080/api/urls \
  -H "Content-Type: application/json" \
  -d '{
    "original_url": "https://www.example.com",
    "custom_alias": "example"
  }'
```

### Get statistics:
```bash
curl http://localhost:8080/api/urls/abc123/stats
```

### Use short URL:
```bash
curl http://localhost:8080/abc123
```

## Logging

The application uses **Logrus** for structured logging. Log levels can be configured via the `LOG_LEVEL` environment variable:

- `debug` - Detailed information for debugging
- `info` - General informational messages (default)
- `warn` - Warning messages
- `error` - Error messages

Example logs:
```
INFO[2024-01-15 10:30:00] Environment variables loaded successfully
INFO[2024-01-15 10:30:00] Connected to MongoDB successfully - Database: urlshortener
INFO[2024-01-15 10:30:00] Dependency injection container initialized
INFO[2024-01-15 10:30:00] Swagger documentation available at /swagger/index.html
INFO[2024-01-15 10:30:00] Server starting on port 8080
INFO[2024-01-15 10:30:00] Swagger UI: http://localhost:8080/swagger/index.html
```

## Code Quality & Best Practices

This project implements several software engineering best practices:

- **Clean Architecture** - Clear separation between layers
- **Interface-Driven Design** - Repository and Service layers use interfaces
- **Dependency Injection** - Loosely coupled components
- **Single Responsibility Principle** - Each layer has one clear purpose
- **Error Handling** - Proper error propagation through layers
- **Type Safety** - Strong typing with Go
- **RESTful API Design** - Following REST conventions
- **API Documentation** - Auto-generated Swagger documentation
- **Structured Logging** - Logrus for consistent, leveled logging

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for a specific package
go test ./services
```

## Development

To extend the application:

1. **Add new features** by following the layered architecture:
   - Define models in `models/`
   - Create repository interface and implementation in `repositories/`
   - Implement business logic in `services/`
   - Add HTTP handlers in `controllers/`
   - Register routes in `routes/`
   - Wire dependencies in `di/wire.go`

2. **Maintain separation of concerns** - Each layer should only interact with adjacent layers

3. **Use interfaces** - Makes code testable and maintainable

## License

MIT
