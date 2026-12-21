# Chat App

A desktop chat application built with Go and Svelte + Tauri.

## Overview

This project is a modern desktop chat application featuring:
- **Backend**: Go API with clean architecture (version 2)
- **Frontend**: Svelte + Tauri desktop application

## Key Features

- Real-time messaging
- Room-based chat organization

## Project Structure

```
/chat-app
├── .git/
├── server_v2/           # Go backend (Fiber + GORM)
│   ├── internal/
│   │   ├── domain/      # Domain models
│   │   ├── delivery/    # HTTP layer
│   │   ├── usecase/     # Business logic
│   │   └── gateway/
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
# Run database migrations
migrate -path db/migrations -database "postgres://username:password@localhost:5432/chat_app" up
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

## Future Improvements

1. Add comprehensive test coverage
2. Authorization
3. API documentation
4. Docker support
5. CI/CD automation
6. Monitoring and logging
7. Security audits
