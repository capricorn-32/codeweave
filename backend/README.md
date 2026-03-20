# CodeWeave Backend

Production-grade collaborative code editor backend built with Go.

## Architecture

This backend follows **Clean Architecture** principles with clear separation of concerns:

```
backend/
├── cmd/server/          # Application entry point
├── internal/
│   ├── domain/          # Domain models and interfaces
│   ├── infrastructure/  # Database, repositories, services, JWT
│   ├── handler/         # HTTP handlers (presentation layer)
│   ├── middleware/      # HTTP middleware (CORS, auth, logging)
│   └── config/          # Configuration management
├── pkg/
│   └── errors/          # Custom error types
├── Makefile             # Build automation
├── go.mod              # Go module definition
└── README.md           # This file
```

## Key Features

- **Clean Architecture**: Separation of concerns with domain, infrastructure, and presentation layers
- **Dependency Injection**: Loose coupling through interfaces
- **Error Handling**: Custom error types with HTTP status codes
- **JWT Authentication**: Secure token-based authentication
- **Database**: PostgreSQL with parameterized queries (SQL injection safe)
- **Password Security**: bcrypt hashing
- **CORS Support**: Cross-origin requests
- **Configuration Management**: Environment variable based config
- **Production Ready**: Graceful shutdown, health checks, proper logging

## Development Setup

### Prerequisites

- Go 1.20+
- PostgreSQL 12+
- Docker & Docker Compose (optional)

### Local Setup

1. **Install dependencies**:
```bash
cd backend
go mod download
```

2. **Create .env file**:
```bash
cp .env.example .env
```

3. **Configure environment variables**:
```env
# Server
PORT=8080
ENVIRONMENT=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=codeweave
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSLMODE=disable

# JWT
JWT_SECRET=your-super-secret-key-change-in-production
JWT_ACCESS_DURATION=60  # minutes
JWT_REFRESH_DURATION=24  # hours

# Compiler
COMPILER_CPP_TIMEOUT=5
COMPILER_PYTHON_TIMEOUT=5
COMPILER_MAX_MEMORY=268435456  # 256MB
```

4. **Run database migrations** (handled at startup)

5. **Start the server**:
```bash
make run
```

Server will start on `http://localhost:8080`

## Build

### Development Build
```bash
make build
./codeweave-server
```

### Production Build
```bash
CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o codeweave-server ./cmd/server
```

### Docker Build
```bash
make docker-build
make docker-run
```

## API Endpoints

### Authentication (No Auth Required)
- `POST /api/v1/auth/signup` - Register new user
- `POST /api/v1/auth/signin` - Login user

### User (Auth Required)
- `GET /api/v1/auth/me` - Get current user
- `PUT /api/v1/auth/me` - Update current user

### Sessions (Auth Required)
- `POST /api/v1/sessions` - Create session
- `GET /api/v1/sessions` - List user's sessions
- `GET /api/v1/sessions/:id` - Get session details
- `PUT /api/v1/sessions/:id` - Update session
- `DELETE /api/v1/sessions/:id` - Delete session
- `POST /api/v1/sessions/:id/collaborators` - Add collaborator

### Files (Auth Required)
- `POST /api/v1/sessions/:session_id/files` - Create file
- `GET /api/v1/sessions/:session_id/files` - List files
- `GET /api/v1/files/:id` - Get file
- `PUT /api/v1/files/:id` - Update file
- `DELETE /api/v1/files/:id` - Delete file
- `GET /api/v1/files/:id/versions` - Get file versions

### Compilation (Auth Required)
- `POST /api/v1/compile/cpp` - Compile C++ code
- `POST /api/v1/compile/python` - Compile Python code

### Health Check (No Auth Required)
- `GET /health` - Health check endpoint

## Architecture Layers

### Domain Layer (`internal/domain`)
- **Models**: User, Session, File, Version, Collaborator, WebSocketMessage
- **Interfaces**: Repository and Service interfaces for dependency injection
- Defines business logic contracts

### Infrastructure Layer (`internal/infrastructure`)
- **Database**: PostgreSQL connection handling and schema initialization
- **Repositories**: Implementation of domain interfaces for data persistence
  - UserRepository
  - SessionRepository
  - FileRepository
  - CollaboratorRepository
- **Services**: Implementation of domain interfaces for business logic
   - `user_service.go`: UserService (registration, authentication, user management)
   - `session_service.go`: SessionService (session CRUD, collaborator management)
   - `file_service.go`: FileService (file CRUD, versioning)
   - `compile_service.go`: CompileService (code compilation)
- **JWT TokenManager**: Token generation and validation

### Backend Structure Conventions

To keep the project maintainable as it grows:

1. Keep one primary concern per file in `internal/infrastructure`.
2. Add new services as `*_service.go` files instead of extending existing large files.
3. Keep repository implementations isolated in `repositories.go` until split by entity is needed.
4. Preserve constructor names (`NewXService`) so dependency wiring in `cmd/server/main.go` remains stable.
5. Prefer adding shared helpers as small private functions near the service that uses them.

### Handler Layer (`internal/handler`)
- HTTP request/response handling
- Request validation
- Response formatting
- Delegates business logic to services

### Middleware Layer (`internal/middleware`)
- **AuthMiddleware**: JWT token validation
- **CORSMiddleware**: Cross-origin resource sharing
- **LoggingMiddleware**: Request logging
- **ErrorHandlingMiddleware**: Centralized error responses

### Config Layer (`internal/config`)
- Environment variable management
- Configuration validation
- Database connection strings

### Error Handling (`pkg/errors`)
- Custom error types (ValidationError, NotFoundError, UnauthorizedError, ConflictError, InternalError)
- HTTP status code mapping
- JSON error responses

## Testing

Run all tests:
```bash
make test
```

Run tests with coverage:
```bash
go test -v -cover ./...
```

## Code Quality

### Format Code
```bash
make fmt
```

### Lint Code
```bash
make lint
```

Requires: `golangci-lint`

## Performance Considerations

1. **Database Connection Pooling**: Configured with `pool: 25, idle: 12`
2. **Request Timeouts**: Configurable read/write timeouts
3. **Password Hashing**: bcrypt with cost factor 12
4. **Prepared Statements**: Parameterized queries prevent SQL injection
5. **Graceful Shutdown**: 5-second shutdown timeout for in-flight requests

## Security Best Practices

1. **Password Security**:
   - Stored as bcrypt hash
   - Minimum 8 characters required
   - Never returned in responses

2. **Authentication**:
   - JWT tokens with configurable expiration
   - Bearer token scheme
   - Token validation on protected routes

3. **Data Protection**:
   - Parameterized SQL queries prevent injection
   - CORS properly configured
   - Input validation on all endpoints

4. **Configuration**:
   - JWT secret configurable via environment
   - Database credentials not in code
   - Different timeouts for development/production

## Deployment

### Docker Compose
```bash
docker-compose up -d backend
```

### Kubernetes
Create a deployment manifest with:
- Database secrets management
- ConfigMap for environment variables
- Service exposure on port 8080
- Health check liveness/readiness probes

### Environment Variables

**Required**:
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`
- `JWT_SECRET` (change from default)

**Optional**:
- `PORT` (default: 8080)
- `ENVIRONMENT` (default: development)
- `DB_SSLMODE` (default: disable)
- `COMPILER_*_TIMEOUT` (default: 5 seconds)

## Database Schema

### Tables
- `users`: User accounts with password hashes
- `sessions`: Collaborative coding sessions
- `collaborators`: Session membership with roles
- `files`: Code files within sessions
- `versions`: File version history

### Indices
- `sessions(owner_id)`: Fast user session lookup
- `files(session_id)`: Fast file lookup by session
- `versions(file_id, created_at)`: Fast version history
- `collaborators(session_id, user_id)`: Fast collaborator lookup

## Future Enhancements

1. **WebSocket Support**: Real-time collaboration
2. **File Sync**: Operational transformation for conflict resolution
3. **Code Compilation**: Sandboxed execution environment
4. **Caching**: Redis for session state
5. **Rate Limiting**: Prevent abuse
6. **Metrics**: Prometheus integration
7. **Logging**: Structured logging with context
8. **Database**: Migration tool (e.g., golang-migrate)

## Contributing

1. Follow Go style guide
2. Add tests for new features
3. Run `make fmt` before committing
4. Keep architecture clean - no circular dependencies

## License

Part of CodeWeave project
