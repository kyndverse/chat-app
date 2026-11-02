# Chat App

A desktop chat application built with Go and Svelte + Tauri.

## Overview

This project is a modern desktop chat application featuring:
- **Backend**: Go API with clean architecture (version 2)
- **Frontend**: Svelte + Tauri desktop application
- **Architecture**: Layered clean architecture with separation of concerns

## Key Features

- Real-time messaging
- JWT authentication
- PostgreSQL database
- Room-based chat organization
- Desktop application packaging with Tauri

## Project Structure

```
/chat-app
├── .git/
├── server_v2/           # Go backend (Fiber + GORM)
│   ├── internal/
│   │   ├── domain/      # Domain models
│   │   ├── delivery/    # HTTP layer
│   │   ├── usecase/     # Business logic
│   │   └── gateway/     # Infrastructure
│   └── cmd/web/         # Entry point
├── web/                 # Frontend (Svelte + Tauri)
├── CLAUDE.md           # Project documentation
└── README.md           # This file
```

## Technology Stack

### Backend
- **Go**: Type-safe, concurrent programming language
- **Fiber**: Fast web framework
- **GORM**: Modern ORM for PostgreSQL
- **JWT**: Token-based authentication

### Frontend
- **Svelte**: Modern JavaScript framework
- **Tauri**: Cross-platform desktop application framework
- **TypeScript**: Type-safe JavaScript

### Database
- **PostgreSQL**: Relational database

## Getting Started

### Backend Development (server_v2)

#### Build and Run
```bash
# Navigate to server_v2 directory
cd server_v2

# Build the binary
go build -o chat-api

# Run the server
./chat-api

# Or run directly
./cmd/web/main.go
```

#### Development Setup
```bash
# Initialize database from migrations
gorm reverse-migration -f db/migrations/init.sql

# Run database migrations
gorm migrate -path db/migrations -database "postgres://username:password@localhost:5432/chat_app" up
```

### Frontend Development (Svelte)

```bash
# Navigate to web directory
cd web

# Install dependencies (first time only)
bun install

# Start development server with hot reload
bun run dev

# Build for production
bun run build
```

### Tauri Desktop Packaging

```bash
cd web
bun run tauri  # macOS/Windows/Linux packaging
```

## Important Notes

- **Database**: Ensure PostgreSQL is running and apply migrations before starting
- **Development**: Start backend first, then frontend
- **Tests**: Currently no tests exist (this is a gap to address)

## Configuration

- Database credentials are in `server_v2/config.json`
- Frontend dependencies in `web/package.json`

## Future Improvements

1. Add comprehensive test coverage
2. API documentation
3. Docker support
4. CI/CD automation
5. Monitoring and logging
6. Security audits

## License

This project is part of a larger development effort.