# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a **learning-focused** Task Management API project built with Go, designed for practicing Go language concepts and professional development patterns. The primary goal is **educational** - to understand and apply Go best practices used in real-world projects through hands-on implementation.

**Learning Approach:**
- Step-by-step guided implementation with educational explanations
- Focus on Go community standards and idioms
- Emphasis on understanding the "why" behind design decisions
- Practical application of professional Go development patterns

The project follows a sprint-based development approach with 8 main phases outlined in `go_http_server_roadmap.md`.

**Tech Stack:**
- Go with `net/http` and `gorilla/mux` 
- JSON-based REST API
- In-memory storage (evolving to SQLite)
- Background processing with goroutines and channels

## Architecture & Development Approach

The project follows a modular architecture with these planned directories:
- `models/` - Task model definitions and data structures
- `handlers/` - HTTP request handlers for API endpoints
- `config/` - Configuration management
- `utils/` - Shared utilities and helpers

**Key API Features:**
- Task CRUD operations with status management (pending, in-progress, completed)
- Priority levels and due date handling
- Search and filtering capabilities
- Background processing for notifications
- Analytics and reporting endpoints

## Development Commands

Since this is a new project, standard Go commands will be used:

```bash
# Initialize Go module
go mod init task-manager-api

# Run the server
go run main.go

# Run tests
go test ./...

# Build binary
go build -o task-manager-api

# Format code
go fmt ./...

# Vet code
go vet ./...
```

## Sprint-Based Development

The project follows a detailed 8-sprint roadmap (see `go_http_server_roadmap.md`):

1. **Sprint 1**: Foundation setup with basic HTTP server
2. **Sprint 2**: Core CRUD read operations with filtering
3. **Sprint 3**: Write operations (POST, PUT, DELETE)
4. **Sprint 4**: Enhanced routing with gorilla/mux and middleware
5. **Sprint 5**: Background processing and notifications
6. **Sprint 6**: Production readiness and configuration
7. **Sprint 7**: Testing and documentation
8. **Sprint 8**: Advanced features (database, users, etc.)

## API Design Patterns

**Endpoint Structure:**
- Base path: `/api/v1/`
- RESTful patterns with proper HTTP methods
- Standardized response format with data, message, status, timestamp
- Comprehensive error handling with structured responses

**Key Endpoints (planned):**
- `GET /api/v1/tasks` - List tasks with filtering
- `GET /api/v1/tasks/{id}` - Get specific task
- `POST /api/v1/tasks` - Create new task
- `PUT/PATCH /api/v1/tasks/{id}` - Update task
- `DELETE /api/v1/tasks/{id}` - Delete task
- `GET /api/v1/analytics/stats` - Analytics endpoints
- `GET /api/v1/health` - Health check

## Learning & Mentoring Guidelines

**MANDATORY CODING APPROACH:** 
- **NEVER write or edit code files directly**
- **ALWAYS provide code instructions for manual typing**
- The developer will type ALL code manually for maximum learning retention
- Claude should provide step-by-step verbal instructions and code snippets to be typed
- This hands-on approach is essential for muscle memory and deep understanding

**IMPORTANT:** This is a learning project. Claude should act as a mentor, providing:

1. **Step-by-Step Guidance:** Break down complex implementations into manageable steps
2. **Educational Explanations:** Always explain WHY certain patterns are used in Go
3. **Best Practice Focus:** Emphasize Go community standards and real-world patterns
4. **Hands-On Learning:** Guide the developer to implement code themselves rather than providing complete solutions
5. **Pattern Recognition:** Help identify and understand common Go idioms and design patterns

## Go Best Practices & Community Standards

**Code Organization:**
- Follow standard Go project layout: https://github.com/golang-standards/project-layout
- Use meaningful package names that reflect functionality
- Keep package interfaces small and focused (Interface Segregation)
- Prefer composition over inheritance

**Error Handling:**
- Always handle errors explicitly (never ignore with `_`)
- Use descriptive error messages with context
- Implement custom error types when appropriate
- Follow the error wrapping patterns with `fmt.Errorf` and `errors.Is/As`

**Concurrency Patterns:**
- Use channels for communication, mutexes for shared state
- Follow "Don't communicate by sharing memory; share memory by communicating"
- Implement graceful shutdown patterns
- Use context for cancellation and timeouts

**Task Model Structure (with Go best practices):**
- Use proper struct tags for JSON serialization
- Implement validation methods on structs
- Use time.Time for timestamps (not strings)
- Define custom types for enums with String() methods
- Status enum: pending, in-progress, completed, cancelled  
- Priority levels: low, medium, high, urgent

**HTTP Handler Patterns:**
- Use proper HTTP status codes consistently
- Implement middleware chain pattern
- Separate concerns: handlers, services, repositories
- Use dependency injection for testability

## Testing Strategy (Go Best Practices)

**Testing Philosophy:**
- Write tests as you learn each concept (TDD approach for learning)
- Use table-driven tests (common Go pattern)
- Test behavior, not implementation details
- Use testify/assert for cleaner test assertions

**Test Structure:**
- Unit tests: `*_test.go` files alongside source
- Integration tests: separate `integration/` directory
- Use build tags for different test types: `// +build integration`
- Mock external dependencies using interfaces

**Coverage & Quality:**
- Target: 80%+ code coverage with meaningful tests
- Test error paths and edge cases
- Use `go test -race` to catch race conditions
- Test task lifecycle: create → update → complete → delete

## Learning Progression Strategy

**Sprint-by-Sprint Learning Focus:**

1. **Sprint 1**: Basic Go syntax, HTTP server concepts, project structure
2. **Sprint 2**: Structs, methods, JSON handling, HTTP methods
3. **Sprint 3**: Error handling, validation, HTTP status codes
4. **Sprint 4**: Interfaces, middleware patterns, dependency injection
5. **Sprint 5**: Goroutines, channels, context usage, graceful shutdown
6. **Sprint 6**: Configuration patterns, environment variables, logging
7. **Sprint 7**: Testing strategies, benchmarking, profiling
8. **Sprint 8**: Database patterns, migrations, advanced Go features

**Key Go Concepts to Master:**
- Interfaces and composition
- Error handling idioms
- Goroutines and channels
- Context propagation
- Testing patterns
- Package design principles

## Community Resources for Learning

- Effective Go: https://go.dev/doc/effective_go
- Go Code Review Comments: https://go.dev/wiki/CodeReviewComments
- Standard Project Layout: https://github.com/golang-standards/project-layout
- Go Proverbs: https://go-proverbs.github.io/