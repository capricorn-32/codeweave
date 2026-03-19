# Build documentation

## Quick Start

### Using Docker Compose
```bash
docker-compose up -d
```

Then access:
- Frontend: http://localhost:3000
- Backend: http://localhost:8080

### Manual Setup

**Backend:**
```bash
cd backend
go mod download
go run *.go
```

**Frontend:**
```bash
cd frontend
npm install
npm start
```

## Build Artifacts

### Backend
```bash
cd backend
go build -o codeweave-server
```

### Frontend
```bash
cd frontend
npm run build
```

## Docker Images

Build images:
```bash
docker build -f docker/Dockerfile.backend -t codeweave-backend .
docker build -f docker/Dockerfile.frontend -t codeweave-frontend .
```

## Deployment

1. Update environment variables in docker-compose.yml
2. Build images
3. Push to registry (if needed)
4. Deploy with docker-compose or Kubernetes
