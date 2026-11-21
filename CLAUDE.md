# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a desktop chat application built with:
- **Backend**: Go (two versions available - `server/` with basic structure and `server_v2/` with enhanced Fiber framework and GORM integration)
- **Frontend**: Svelte + Tauri (desktop application)
- **Architecture**: Clean Architecture with Go modules, following a layered pattern:
  - `internal/` contains:
    - `domain/` - Domain models and error handling
    - `model/` - Data models
    - `repository/` - Data access layer
    - `usecase/` - Business logic
    - `gateway/` - Infrastructure layer
    - `delivery/` - HTTP layer (controllers, middleware, routes)
    - `config/` - Configuration and application setup
  - `cmd/web/` - Entry point for the web server

## Development Environment

### Backend (Go API)

The project has two Go implementations:
1. **server/** - Basic Go implementation
2. **server_v2/** - Enhanced version with Fiber web framework, GORM, and improved architecture

### Frontend (Svelte + Tauri)
- Built with SvelteKit
- Uses TypeScript
- Includes Tauri for desktop packaging

## Common Development Commands

### Backend Development (server_v2)

**Building and Running:**
```bash
# Navigate to server_v2 directory
# Build the binary (builds with current Go version automatically)
go build -o chat-api

# Run the server
./chat-api

# Or run directly
./server_v2/cmd/web/main.go
```

**Development Setup:**
```bash
# Initialize database from migrations
gorm reverse-migration -f server_v2/db/migrations/init.sql

# Run database migrations
gorm migrate -path server_v2/db/migrations -database "postgres://username:password@localhost:5432/chat_app" up
```

**Go Module Commands:**
```bash
# Tidy dependencies
go mod tidy

# Run tests
# Note: Currently no tests exist in the codebase
# Tests would typically be run with: go test ./...

# Run linting (if configured)
# Common tools: golangci-lint, staticcheck, etc.
```

### Frontend Development (Svelte)

**Development:**
```bash
# Navigate to web directory
cd web

# Install dependencies (first time only)
# bun install (or npm install/yarn install)

# Start development server with hot reload
bun run dev
# or
npm run dev

# Build for production
bun run build

# Preview production build
bun run preview

# Type checking
bun run check

# Linting
bun run lint

# Formatting
bun run format
```

**Tauri Commands (for desktop packaging):**
```bash
cd web
bun run tauri (for macOS/Windows/Linux packaging)
```

### Testing

**Current State:**
- No tests exist in the codebase
- This is a gap that should be addressed
- Tests should cover:
  - Unit tests for all business logic in usecases
  - Integration tests for API endpoints
  - Frontend component tests

**Test Structure:**
- Go tests would typically follow Go conventions: `*_test.go` files
- Svelte tests would use testing libraries like Vitest or Playwright

## Architecture Patterns

### Backend Architecture (server_v2)

**Layered Clean Architecture:**
1. **Adapters (Outer Layer):** HTTP controllers, CLI
2. **Use Cases (Business Logic):** usecase/ directory
3. **Entities (Core):** model/, domain/ directories
4. **Frameworks (Inner Layer):** database drivers, web frameworks

**Code Organization:**
```
/internal/
├── config/          # Configuration and dependency injection
├── delivery/        # HTTP API layer (controllers, middleware)
│   ├── http/       # HTTP controllers
│   ├── middleware/ # Authentication/authorization
│   └── route/      # Route setup
├── domain/          # Domain models and business rules
├── gateway/         # Infrastructure adapters
├── model/           # GORM models
├── repository/      # Data access layer
├── usecase/         # Business logic
└── auth/            # Authentication domain
└── delivery/        # Message delivery domain
```

**Key Design Decisions:**
- **Fiber Framework**: Fast, minimalist web framework with excellent middleware support
- **GORM**: Active record pattern for database access
- **JWT Authentication**: Token-based authentication with session management
- **PostgreSQL**: Primary database with connection pooling
- **Clean Architecture**: Separation of concerns and testability

### Database Schema

**Main Tables (defined in init.sql):**
- `users` - User accounts with authentication
- `sessions` - JWT sessions with token hashing
- `rooms` - Chat rooms with different types (default/group)
- `room_members` - Many-to-many relationship between users and rooms
- `messages` - Chat messages with content validation

**Key Features:**
- Password hashing for security
- Session management with expiration
- Room membership management
- Message validation (max 5000 chars, non-empty)
- Role-based access control (user/admin for rooms, member/admin/owner for room membership)

## Development Workflow

### Starting Development

1. **Backend:** Start the Go API server first
2. **Frontend:** Then start the Svelte + Tauri development server
3. **Database:** Ensure database migrations are applied

### Code Quality Guidelines

**Go Code Style:**
- Use standard Go formatting (run `go fmt`)
- Follow Go module conventions
- Include proper error handling with custom error types
- Use interfaces for testability

**Frontend Code Style:**
- SvelteKit conventions
- TypeScript for type safety
- Tailwind CSS for styling
- ESLint for linting
- Prettier for formatting

**API Design:**
- RESTful API design
- JSON request/response formats
- Authentication via JWT in Authorization header
- Proper HTTP status codes
- Error responses with structured messages

## Important Notes

1. **No Tests Exist**: The codebase currently lacks comprehensive tests. This is a significant gap.

2. **Two Backend Versions**: There are two Go implementations. `server_v2/` is the more complete version with enhanced features and proper architecture.

3. **Development Setup**: Requires Go 1.26.5+ and a PostgreSQL database with the proper schema.

4. **Configuration**: Database credentials are in `server_v2/config.json` (includes postgres credentials for development).

5. **Frontend Dependencies**: The web directory has its own package.json and bun.lock file. Use bun for dependency management.

6. **Architecture**: The backend follows a clean architecture pattern with proper separation of concerns, making it testable and maintainable.

## Security Considerations

- Passwords are hashed using bcrypt (visible in codebase)
- JWT tokens are hashed before storage
- Input validation is performed on all data
- Database connection uses proper authentication
- Error messages don't leak sensitive information

## Future Improvements

1. **Add Tests**: Implement comprehensive test coverage
2. **API Documentation**: Add proper API documentation
3. **Docker Support**: Containerize the application
4. **CI/CD**: Set up automated testing and deployment
5. **Monitoring**: Add metrics and logging
6. **Security**: Regular security audits and updates

## Common Issues and Solutions

**Database Connection Issues:**
- Ensure PostgreSQL is running
- Verify credentials in config.json
- Apply migrations with `go run ./db/migrations`

**Build Issues:**
- Ensure all dependencies are installed (`go mod tidy`)
- Check Go version compatibility
- Verify module paths

**Frontend Build Issues:**
- Clear node_modules and reinstall if conflicts arise
- Check for conflicting ports
- Ensure TypeScript is properly configured