# Deployment Guide

## Development Deployment (Local)

### Option 1: Docker Compose (Recommended)
```bash
cd /path/to/codeweave1
docker compose up -d
```

Access:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- PostgreSQL: localhost:5433

### Option 2: Manual Setup

**Prerequisites:**
- Go 1.20+
- Node.js 18+
- PostgreSQL 15+
- Compiler (g++, Python 3)

**Backend:**
```bash
cd backend

# Create environment file
cat > .env << EOF
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=codeweave
JWT_SECRET=change-me-in-production
EOF

# Create database
createdb codeweave

# Install and run
go mod download
go run ./cmd/server
```

**Frontend:**
```bash
cd frontend

# Set environment
export REACT_APP_API_URL=http://localhost:8080/api/v1
export REACT_APP_WS_URL=ws://localhost:8080

# Install and run
npm install
npm start
```

## Production Deployment

### On Linux Server

**Prerequisites:**
- Go 1.20+
- Node.js 18+
- PostgreSQL 15+
- Nginx/Apache
- systemd

**Steps:**

1. **Set up PostgreSQL**
   ```bash
   sudo apt-get install postgresql postgresql-contrib
   sudo -u postgres createdb codeweave
   sudo -u postgres psql << EOSQL
   CREATE USER codeweave WITH PASSWORD 'strong-password';
   ALTER ROLE codeweave SET client_encoding TO 'utf8';
   GRANT ALL PRIVILEGES ON DATABASE codeweave TO codeweave;
   EOSQL
   ```

2. **Build Backend**
   ```bash
   cd backend
   go build -o codeweave-server
   chmod +x codeweave-server
   sudo mv codeweave-server /usr/local/bin/
   ```

3. **Install Backend Service**
   ```bash
   sudo tee /etc/systemd/system/codeweave-backend.service > /dev/null <<EOF
   [Unit]
   Description=CodeWeave Backend Service
   After=network.target postgresql.service

   [Service]
   Type=simple
   User=codeweave
   ExecStart=/usr/local/bin/codeweave-server
   Restart=on-failure
   RestartSec=10
   EnvironmentFile=/etc/codeweave/backend.env

   [Install]
   WantedBy=multi-user.target
   EOF

   sudo systemctl daemon-reload
   sudo systemctl enable codeweave-backend
   sudo systemctl start codeweave-backend
   ```

4. **Build Frontend**
   ```bash
   cd frontend
   npm install
   npm run build
   sudo mkdir -p /var/www/codeweave
   sudo cp -r build/* /var/www/codeweave/
   ```

5. **Configure Nginx**
   ```bash
   sudo tee /etc/nginx/sites-available/codeweave > /dev/null <<EOF
   upstream codeweave_backend {
       server localhost:8080;
   }

   server {
       listen 80;
       server_name yourdomain.com;

       # Frontend
       location / {
           root /var/www/codeweave;
           try_files \$uri \$uri/ /index.html;
       }

       # Backend API
       location /api {
           proxy_pass http://codeweave_backend;
           proxy_set_header Host \$host;
           proxy_set_header X-Real-IP \$remote_addr;
       }

       # WebSocket
       location /ws {
           proxy_pass http://codeweave_backend;
           proxy_http_version 1.1;
           proxy_set_header Upgrade \$http_upgrade;
           proxy_set_header Connection "upgrade";
           proxy_set_header Host \$host;
       }
   }
   EOF

   sudo ln -s /etc/nginx/sites-available/codeweave /etc/nginx/sites-enabled/
   sudo nginx -t
   sudo systemctl restart nginx
   ```

6. **Enable HTTPS (Let's Encrypt)**
   ```bash
   sudo apt-get install certbot python3-certbot-nginx
   sudo certbot --nginx -d yourdomain.com
   ```

### Docker Swarm/Kubernetes

**Using docker-compose in production:**
```bash
# Build images
docker build -f docker/Dockerfile.backend -t codeweave-backend:latest .
docker build -f docker/Dockerfile.frontend -t codeweave-frontend:latest .

# Tag for registry
docker tag codeweave-backend:latest myregistry/codeweave-backend:latest
docker tag codeweave-frontend:latest myregistry/codeweave-frontend:latest

# Push to registry
docker push myregistry/codeweave-backend:latest
docker push myregistry/codeweave-frontend:latest
```

**Production docker-compose.yml:**
```yaml
version: '3.9'
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: codeweave
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: codeweave
    volumes:
      - postgres_data:/var/lib/postgresql/data
    restart: always

  backend:
    image: myregistry/codeweave-backend:latest
    environment:
      PORT: 8080
      DB_HOST: postgres
      DB_USER: codeweave
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: codeweave
      JWT_SECRET: ${JWT_SECRET}
    ports:
      - "8080:8080"
    depends_on:
      - postgres
    restart: always

  frontend:
    image: myregistry/codeweave-frontend:latest
    environment:
      REACT_APP_API_URL: https://yourdomain.com/api/v1
      REACT_APP_WS_URL: wss://yourdomain.com
    ports:
      - "3000:3000"
    restart: always
```

## Environment Variables for Production

### Backend (.env)
```
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=codeweave
DB_PASSWORD=strong-password
DB_NAME=codeweave
JWT_SECRET=generate-strong-random-string
REDIS_HOST=localhost
REDIS_PORT=6379
LOG_LEVEL=info
```

### Frontend
```
REACT_APP_API_URL=https://yourdomain.com/api/v1
REACT_APP_WS_URL=wss://yourdomain.com
```

## Backup & Recovery

### Database Backup
```bash
# Daily backup
sudo -u postgres pg_dump codeweave > /backup/codeweave-$(date +%Y%m%d).sql

# Restore
sudo -u postgres psql codeweave < /backup/codeweave-20240318.sql
```

### Application Backup
```bash
# Backup code
tar -czf /backup/codeweave-app-$(date +%Y%m%d).tar.gz /usr/local/bin/codeweave-server /var/www/codeweave
```

## Monitoring

### Logs
```bash
# Backend logs
sudo journalctl -u codeweave-backend -f

# Nginx logs
sudo tail -f /var/log/nginx/error.log
sudo tail -f /var/log/nginx/access.log
```

### Health Checks
```bash
# Check backend
curl http://localhost:8080/health

# Check frontend
curl http://localhost:3000
```

### Performance Monitoring
- Install Prometheus for metrics
- Set up Grafana for visualization
- Configure alerts for critical metrics

## Scaling Considerations

1. **Read Replicas:** PostgreSQL streaming replication
2. **Load Balancer:** Nginx/HAProxy for multiple backend instances
3. **CDN:** CloudFlare/AWS CloudFront for static assets
4. **Caching:** Redis for session/data caching
5. **Auto-scaling:** Container orchestration (Kubernetes)

## Troubleshooting

### Backend won't start
```bash
# Check systemd errors
sudo journalctl -u codeweave-backend -n 50

# Test database connection
nc -zv localhost 5432
```

### Frontend shows blank page
```bash
# Check browser console for errors
# Verify REACT_APP_API_URL is set correctly
# Check Nginx logs
sudo tail -f /var/log/nginx/error.log
```

### WebSocket connection failures
```bash
# Check firewall rules
sudo ufw allow 8080/tcp
# Verify proxy settings in Nginx
```

## Rollback Procedure

```bash
# Rollback to previous version
sudo systemctl stop codeweave-backend
sudo cp /backup/codeweave-server.backup /usr/local/bin/codeweave-server
sudo systemctl start codeweave-backend

# Database rollback
sudo -u postgres psql codeweave < /backup/codeweave-previous.sql
```

## Security Hardening

1. **Firewall:** Only allow necessary ports
   ```bash
   sudo ufw allow 22/tcp  # SSH
   sudo ufw allow 80/tcp  # HTTP
   sudo ufw allow 443/tcp # HTTPS
   ```

2. **SSL/TLS:** Use certificates from Let's Encrypt

3. **Environment Variables:** Use secret management tools
   - Vault, AWS Secrets Manager, or similar

4. **Database:** Regular security updates
   ```bash
   sudo apt-get update && sudo apt-get upgrade
   ```

5. **Application:** Enable rate limiting in Nginx
   ```nginx
   limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
   limit_req zone=api burst=20 nodelay;
   ```

## Maintenance Schedule

- **Daily**: Monitor logs, check health
- **Weekly**: Database backups, review metrics
- **Monthly**: Security updates, dependency updates
- **Quarterly**: Performance optimization, capacity planning
