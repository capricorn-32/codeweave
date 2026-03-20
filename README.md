# CodeWeave - Collaborative Code Editor

A web-based collaborative code editor allowing multiple users to write, edit, and compile code in real-time. Built with Go backend and React frontend.

## Features

- ✅ Real-time collaborative editing with WebSocket
- ✅ Support for C++ and Python
- ✅ Code compilation and execution
- ✅ User authentication with JWT
- ✅ Session management
- ✅ File versioning
- ✅ Dark mode UI

## Project Structure

```
codeweave1/
├── backend/              # Go backend service
│   ├── main.go          # Entry point
│   ├── database.go       # Database setup
│   ├── models.go         # Data models
│   ├── middleware.go     # Auth middleware
│   ├── auth_handlers.go  # Authentication endpoints
│   ├── session_handlers.go # Session management
│   ├── file_handlers.go  # File operations
│   ├── compile_handlers.go # Compilation & execution
│   ├── websocket_handler.go # Real-time collaboration
│   └── go.mod/go.sum     # Dependencies
│
├── frontend/             # React frontend
│   ├── src/
│   │   ├── App.tsx       # Main component
│   │   ├── index.tsx     # Entry point
│   │   ├── components/   # React components
│   │   ├── pages/        # Page components
│   │   ├── services/     # API service
│   │   ├── hooks/        # Custom hooks
│   │   └── store/        # State management
│   ├── package.json      # Dependencies
│   └── tailwind.config.js # Tailwind CSS config
│
├── docker/               # Docker configurations
│   ├── Dockerfile.backend
│   └── Dockerfile.frontend
│
├── docker-compose.yml    # Docker Compose setup
├── .env                  # Environment variables
└── README.md            # This file
```

## Setup & Installation

### Prerequisites

- Docker & Docker Compose (recommended)
- OR:
  - Go 1.20+
  - Node.js 18+
  - PostgreSQL 15+

### Option 1: Using Docker Compose (Easiest)

```bash
# Clone or download the project
cd codeweave1

# Start services
docker-compose up -d

# Frontend: http://localhost:3000
# Backend: http://localhost:8080
```

### Docker Change Sync (Important)

- If you run development compose (`docker-compose.dev.yml`), backend source is mounted as a volume and hot reload is enabled, so code changes are reflected automatically.
- If you run standard compose (`docker-compose.yml`), backend runs from a built image, so after backend code changes you must rebuild and restart.
- Dev backend dependencies are baked into `docker/Dockerfile.backend.dev`, so startup does not install Alpine packages on every `up`.

Rebuild command for standard compose:

```bash
docker-compose up -d --build backend
```

### Option 2: Manual Setup

**Backend:**

```bash
cd backend

# Create .env file
cat > .env << EOF
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=codeweave
JWT_SECRET=your-secret-key-change-in-production
EOF

# Setup PostgreSQL database
createdb codeweave

# Install dependencies
go mod download

# Run server
go run *.go

# Server runs on http://localhost:8080
```

**Frontend:**

```bash
cd frontend

# Install dependencies
npm install

# Set environment variables
export REACT_APP_API_URL=http://localhost:8080/api/v1
export REACT_APP_WS_URL=ws://localhost:8080

# Start dev server
npm start

# Frontend runs on http://localhost:3000
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/signup` - Create account
- `POST /api/v1/auth/signin` - Login
- `POST /api/v1/auth/refresh` - Refresh token

### Sessions
- `POST /api/v1/sessions` - Create session
- `GET /api/v1/sessions` - List sessions
- `GET /api/v1/sessions/:id` - Get session
- `PUT /api/v1/sessions/:id` - Update session
- `DELETE /api/v1/sessions/:id` - Delete session
- `POST /api/v1/sessions/:id/join` - Join session

### Files
- `POST /api/v1/sessions/:id/files` - Create file
- `GET /api/v1/sessions/:id/files` - List files
- `GET /api/v1/files/:id` - Get file
- `PUT /api/v1/files/:id` - Update file content
- `DELETE /api/v1/files/:id` - Delete file

### Compilation & Execution
- `POST /api/v1/compile` - Compile code
- `POST /api/v1/execute` - Execute code

### Version History
- `GET /api/v1/files/:id/versions` - Get file versions
- `POST /api/v1/files/:id/versions` - Create version snapshot
- `GET /api/v1/files/:id/versions/:version` - Get specific version

### WebSocket
- `GET /ws` - WebSocket connection
  - Query params: `session_id`, `user_id`

## WebSocket Messages

### Message Format
```json
{
  "type": "edit|cursor|join|leave|compile|execute",
  "session_id": "uuid",
  "user_id": "uuid",
  "file_id": "uuid",
  "timestamp": 1234567890,
  "payload": {}
}
```

### Message Types
- `edit` - Code edit with position and content
- `cursor` - Cursor position update
- `join` - User joined session
- `leave` - User left session
- `compile` - Compile code
- `execute` - Execute code

## Database Schema

### Users
```sql
- id (UUID, Primary Key)
- email (String, Unique)
- username (String)
- password_hash (String)
- avatar_url (String)
- created_at, updated_at (Timestamp)
```

### Sessions
```sql
- id (UUID, Primary Key)
- owner_id (UUID, Foreign Key)
- title, description (String)
- permission_level (Enum: read-only, edit, execute)
- created_at, updated_at, expires_at (Timestamp)
```

### Files
```sql
- id (UUID, Primary Key)
- session_id (UUID, Foreign Key)
- filename (String)
- language (Enum: cpp, python)
- content (Text)
- created_by (UUID, Foreign Key)
- created_at, updated_at (Timestamp)
```

### Versions
```sql
- id (UUID, Primary Key)
- file_id (UUID, Foreign Key)
- content (Text)
- version_number (Integer)
- created_by (UUID, Foreign Key)
- created_at (Timestamp)
```

## Configuration

### Environment Variables

**Backend (.env)**
```
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=codeweave
JWT_SECRET=your-secret-key-change-in-production
```

**Frontend (.env or export)**
```
REACT_APP_API_URL=http://localhost:8080/api/v1
REACT_APP_WS_URL=ws://localhost:8080
```

## Development

### Backend Development
```bash
cd backend
go run *.go          # Run with hot reload using: air (install: go install github.com/cosmtrek/air@latest)
```

### Frontend Development
```bash
cd frontend
npm start            # Runs with hot reload
```

### Building for Production

**Backend:**
```bash
cd backend
go build -o codeweave-server
./codeweave-server
```

**Frontend:**
```bash
cd frontend
npm run build        # Creates optimized build in build/
```

## Testing

Create test user:
```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "username": "testuser"
  }'
```

Login:
```bash
curl -X POST http://localhost:8080/api/v1/auth/signin \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

## Performance Notes

- Edit propagation: <500ms latency with WebSocket
- Compilation time: <2 seconds for single files
- Supports 5+ concurrent collaborators
- File size limit: 10MB
- Execution timeout: 10 seconds
- Memory limit: 256MB per process

## Security Considerations

- JWT authentication with 24-hour token expiry
- TLS/HTTPS in production
- Sandboxed code execution
- Input validation on all endpoints
- SQL injection prevention with parameterized queries
- CORS enabled for trusted origins

## Troubleshooting

**Database connection error:**
- Ensure PostgreSQL is running and credentials are correct
- Check DB_HOST, DB_PORT, DB_USER, DB_PASSWORD in .env

**WebSocket connection failed:**
- Check that backend is running on correct port
- Ensure REACT_APP_WS_URL is set correctly
- Check browser console for errors

**Compilation/Execution errors:**
- Ensure g++/gcc and python3 are installed in the container/system
- Check file language is set correctly (cpp/python)

## Future Enhancements

- [ ] Additional languages (Java, JavaScript, Go)
- [ ] AI-assisted code suggestions
- [ ] Video/audio chat integration
- [ ] Integrated debugger
- [ ] Plugin marketplace
- [ ] Advanced themes and syntax highlighting

## License

MIT

## Support

For issues and questions, please refer to the PRD.md file for detailed specifications.
