# Quick Start Guide

## 5-Minute Setup (Using Docker)

### Prerequisites
- Docker Desktop installed
- Port 3000 and 8080 available

### Steps

1. **Navigate to project**
   ```bash
   cd /path/to/codeweave1
   ```

2. **Start everything**
   ```bash
   docker-compose up -d
   ```

3. **Wait for services to start** (2-3 minutes)
   ```bash
   docker-compose logs -f
   ```

4. **Access the app**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

5. **Create account**
   - Click "Sign up" on login page
   - Enter email, username, password
   - Click "Sign up"

6. **Create a session**
   - Click "New Session"
   - Enter title: "My First Code"
   - Enter description: "Learning CodeWeave"
   - Click "Create"

7. **Start coding**
   - Click "Add File" 
   - Enter filename: "main.cpp"
   - Select language: "C++"
   - Click "Add File"
   - Write some C++ code
   - Click "Compile" or "Run"

8. **Invite collaborators**
   - Share the session URL with others
   - They can join and edit in real-time

## Auto Reload Development (Recommended)

If you want changes to apply automatically without rebuilding images each time, run the dev compose overlay:

```bash
cd /path/to/codeweave1

# Start with hot reload for backend and frontend
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d

# Follow logs
docker compose -f docker-compose.yml -f docker-compose.dev.yml logs -f backend frontend
```

What you get:
- Backend hot reload with `air` when Go files change
- Frontend hot reload with `npm start` when React files change
- Postgres and Redis still run in Docker

Stop dev mode:

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml down
```

## Without Docker (Manual Setup)

### Backend Setup

```bash
# Terminal 1: Backend
cd backend

# Create environment file
cat > .env << EOF
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=codeweave
JWT_SECRET=dev-secret-key
EOF

# Setup database (macOS/Linux)
createdb codeweave

# Run backend
go run *.go
```

### Frontend Setup

```bash
# Terminal 2: Frontend
cd frontend

# Build dependencies
npm install

# Start development server
npm start
```

**The app will open at http://localhost:3000**

## Common Commands

### Docker
```bash
# View logs
docker-compose logs -f backend
docker-compose logs -f frontend

# Stop services
docker-compose down

# Restart services
docker-compose restart

# View running containers
docker ps
```

### Database
```bash
# Connect to PostgreSQL
psql -U postgres -d codeweave

# View users
SELECT * FROM users;

# View sessions
SELECT * FROM sessions;

# Clear all data
docker-compose down -v
```

### Backend
```bash
cd backend

# Build binary
go build -o codeweave-server

# Run tests
go test ./...

# Format code
gofmt -w .
```

### Frontend
```bash
cd frontend

# Install dependencies
npm install

# Start dev server
npm start

# Build for production
npm run build

# Run tests
npm test
```

## Testing Workflows

### Test User Creation
```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "password123"
  }'
```

### Test Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/signin \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }' | jq .access_token
```

### Test API (with token)
```bash
TOKEN="your-access-token-from-login"

curl -X GET http://localhost:8080/api/v1/sessions \
  -H "Authorization: Bearer $TOKEN"
```

## Troubleshooting

### Port Already in Use
```bash
# Check what's using port 3000
lsof -i :3000

# Check what's using port 8080
lsof -i :8080

# Kill process (adjust PID)
kill -9 <PID>
```

### Database Connection Error
```bash
# Check PostgreSQL is running
psql postgres

# Check database exists
psql -l | grep codeweave

# Recreate database
dropdb codeweave
createdb codeweave
```

### Cannot Access Frontend
```bash
# Check if Node is running
npm start

# Check if port 3000 is available
lsof -i :3000

# Check environment variables
echo $REACT_APP_API_URL
```

### Code Compilation Not Working
```bash
# Check if g++ is installed
which g++

# Check if python3 is installed
which python3

# On macOS, install with:
brew install gcc python@3.11
```

## Next Steps

1. **Explore the Code**
   - Review [ARCHITECTURE.md](docs/ARCHITECTURE.md)
   - Read through [API.md](docs/API.md)

2. **Try Features**
   - Create multiple sessions
   - Invite others to collaborate
   - Test C++ and Python code
   - Use version history

3. **Customize**
   - Change JWT secret in .env
   - Modify UI components in frontend/src
   - Add new API endpoints in backend

4. **Deploy**
   - Follow [DEPLOYMENT.md](docs/DEPLOYMENT.md)
   - Set up production database
   - Configure HTTPS/SSL
   - Set strong environment variables

## Getting Help

- Check [docs/](docs/) folder for detailed guides
- Review [README.md](README.md) for full documentation
- Check [docs/API.md](docs/API.md) for API reference
- Look at PRD.md for feature specifications

## Project Files

```
codeweave1/
├── backend/                  # Go backend
├── frontend/                 # React frontend
├── docker/                   # Docker configs
├── docs/                     # Documentation
├── docker-compose.yml        # Compose file
├── .env.example             # Example env vars
├── setup.sh                 # Setup script
├── README.md                # Main docs
├── .gitignore               # Git ignore
└── PRD.md                   # Requirements
```

## Support Files

- **README.md** - Complete project documentation
- **ARCHITECTURE.md** - System design and architecture
- **API.md** - Detailed API reference
- **DEPLOYMENT.md** - Deployment instructions
- **BUILD.md** - Building executables
- **CONTRIBUTING.md** - Contribution guidelines
- **PRD.md** - Product requirements document

---

**Lost? Start with docker-compose up -d and visit http://localhost:3000!**
