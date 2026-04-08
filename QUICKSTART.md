# Quick Start Guide - DOTS SHAMA

## Prerequisites

- Go 1.23+
- PostgreSQL 15+
- Docker & Docker Compose (optional, for containerized setup)

---

## Option 1: Local Development (without Docker)

### 1. Setup Database

```bash
# Start PostgreSQL (depends on your OS)
# For Ubuntu/Debian:
sudo systemctl start postgresql

# Create database
sudo -u postgres psql
CREATE DATABASE dots_shama_db;
\q
```

### 2. Configure Environment

```bash
# Copy and edit .env file
cp .env.example .env
# The .env file is already created with default values
```

### 3. Run Database Migrations

```bash
# Install golang-migrate CLI
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
make migrateup
```

### 4. Install Dependencies

```bash
go mod download
```

### 5. Run the Application

```bash
# Using air (live reload)
air

# Or directly with go
go run cmd/api/main.go serve-all
```

The server will start at `http://localhost:8000`

---

## Option 2: Docker Compose (Recommended)

### 1. Build and Start Services

```bash
docker-compose up --build
```

This will:
- Start PostgreSQL container
- Run the backend container
- Automatically connect to the database

### 2. Run Migrations (in a separate terminal)

```bash
# Install migrate CLI if not already installed
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
docker-compose exec backend migrate -path /db/migrations -database "postgresql://postgres:postgres@postgres:5432/dots_shama_db?sslmode=disable" up
```

---

## Testing the API

### 1. Register a User

```bash
curl -X POST http://localhost:8000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 2. Login

```bash
curl -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

Save the `token` from the response.

### 3. Create a Task

```bash
curl -X POST http://localhost:8000/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "title": "My First Task",
    "description": "This is a test task",
    "status": "TODO"
  }'
```

### 4. List Tasks

```bash
curl -X GET http://localhost:8000/api/v1/tasks \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 5. Health Check

```bash
curl http://localhost:8000/health
```

---

## WebSocket Chat Testing

You can test the WebSocket chat using `wscat`:

```bash
# Install wscat
npm install -g wscat

# Connect to chat (replace TOKEN with actual JWT token)
wscat -c "ws://localhost:8000/api/v1/ws/chat?channel=general&name=John"
```

Then send messages:
```json
{"content": "Hello, world!"}
```

---

## File Upload Testing

```bash
# Upload a file
curl -X POST http://localhost:8000/api/v1/files \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -F "file=@/path/to/your/file.pdf"

# List files
curl -X GET http://localhost:8000/api/v1/files \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"

# Download a file
curl -X GET http://localhost:8000/api/v1/files/1/download \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -O
```

---

## Project Structure

```
go-gin-starter/
├── cmd/
│   └── api/
│       └── main.go              # Entry point
├── internal/
│   ├── auth/                    # Authentication module
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── router.go
│   ├── task/                    # Task management module
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── router.go
│   ├── workflow/                # Workflow approval module
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── router.go
│   ├── chat/                    # Real-time chat module
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── router.go
│   ├── file/                    # File management module
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── router.go
│   ├── config/                  # Configuration
│   ├── database/                # Database connection
│   ├── middleware/              # HTTP middleware
│   ├── entity/                  # Domain entities
│   ├── dto/                     # Data transfer objects
│   ├── pkg/                     # Shared utilities
│   └── server/                  # HTTP server setup
├── db/
│   ├── migrations/              # Database migrations
│   ├── query/                   # SQL queries for sqlc
│   └── schema.sql               # Database schema
├── uploads/                     # Uploaded files (gitignored)
├── docker-compose.yml           # Docker orchestration
├── Dockerfile                   # Container image
├── Makefile                     # Build commands
└── API.md                       # API documentation
```

---

## Available Make Commands

```bash
# Run tests
make test

# Run tests with coverage
make test-cover

# Create new migration
make migratecreate name=migration_name

# Run migrations up
make migrateup

# Run migrations down
make migratedown

# Force migration version
make migrateforce
```

---

## Default Configuration

- **HTTP Server**: `localhost:8000`
- **Database**: PostgreSQL on `localhost:5432`
- **Database Name**: `dots_shama_db`
- **JWT Duration**: 1440 minutes (24 hours)
- **Bcrypt Cost**: 10

---

## Troubleshooting

### Database Connection Error
- Ensure PostgreSQL is running
- Check `.env` file database credentials
- Verify port 5432 is not blocked

### Migration Errors
- Check if migration table exists
- Use `make migratedown` to rollback and retry
- Use `make migrateforce` if stuck

### Build Errors
- Run `go mod tidy` to update dependencies
- Ensure Go version is 1.23 or higher
- Clear build cache: `go clean -cache`

---

## Next Steps

1. Review `API.md` for complete API documentation
2. Test all endpoints using Postman or curl
3. Explore the modular architecture
4. Add new features following the same pattern

Happy coding! 🚀
