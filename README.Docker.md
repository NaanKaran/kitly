# Docker Deployment Guide

This guide explains how to deploy the Kitly URL Shortener using Docker.

## Prerequisites

- Docker (v20.10+)
- Docker Compose (v2.0+)

## Quick Start

### 1. Using Docker Compose (Recommended)

Deploy the entire stack (MongoDB + Backend + Frontend) with one command:

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down

# Stop and remove volumes (warning: deletes database)
docker-compose down -v
```

The services will be available at:
- **Frontend**: http://localhost
- **Backend API**: http://localhost:8080
- **MongoDB**: localhost:27017

Default admin credentials:
- Email: `admin@kitly.com`
- Password: `admin123`

### 2. Building Individual Containers

#### Backend

```bash
cd backend
docker build -t kitly-backend .
docker run -d \
  -p 8080:8080 \
  -e MONGO_URI="mongodb://admin:admin123@mongodb:27017" \
  -e MONGO_DATABASE="kitlydb" \
  -e JWT_SECRET="your-secret-key" \
  --name kitly-backend \
  kitly-backend
```

#### Frontend

**Important**: The frontend requires the API URL to be set at **build time** using build arguments.

```bash
cd frontend

# Build with API URL (replace with your backend URL)
docker build --build-arg VITE_API_URL=http://localhost:8080 -t kitly-frontend .

# Or use your server IP
docker build --build-arg VITE_API_URL=http://20.198.17.202:8080 -t kitly-frontend .

# Run the container
docker run -d \
  -p 80:80 \
  --name kitly-frontend \
  kitly-frontend
```

**Note**: The `VITE_API_URL` environment variable is baked into the build at build time. If you need to change the API URL, you must rebuild the image with the new URL.

## Configuration

### Environment Variables

Create a `.env` file in the root directory (see `.env.example`):

```env
# MongoDB
MONGO_URI=mongodb://admin:admin123@mongodb:27017
MONGO_DATABASE=kitlydb

# JWT
JWT_SECRET=change-this-to-a-secure-random-string

# Server
PORT=8080
GIN_MODE=release

# Admin User
ADMIN_EMAIL=admin@yourdomain.com
ADMIN_PASSWORD=secure-password-here
ADMIN_NAME=Admin User

# Frontend
VITE_API_URL=http://localhost:8080
```

### Docker Compose Override

For production, create a `docker-compose.prod.yml`:

```yaml
version: '3.8'

services:
  backend:
    environment:
      GIN_MODE: release
      JWT_SECRET: ${JWT_SECRET}
    restart: always

  frontend:
    restart: always

  mongodb:
    restart: always
```

Run with:
```bash
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

## Health Checks

All services include health checks:

```bash
# Check service health
docker-compose ps

# Check specific service
curl http://localhost:8080/health  # Backend
curl http://localhost/health       # Frontend
```

## Data Persistence

MongoDB data is persisted in Docker volumes:
- `mongodb_data` - Database files
- `mongodb_config` - Configuration files

### Backup Database

```bash
# Backup
docker exec kitly-mongodb mongodump --uri="mongodb://admin:admin123@localhost:27017" --out=/backup
docker cp kitly-mongodb:/backup ./backup

# Restore
docker cp ./backup kitly-mongodb:/backup
docker exec kitly-mongodb mongorestore --uri="mongodb://admin:admin123@localhost:27017" /backup
```

## Production Deployment

### 1. Update Environment Variables

```bash
# Generate secure JWT secret
openssl rand -base64 32

# Update .env file with production values
```

### 2. Use Production Mode

```bash
# Build with production settings
docker-compose build --no-cache

# Start in production mode
GIN_MODE=release docker-compose up -d
```

### 3. Add Reverse Proxy (Nginx/Traefik)

For HTTPS and domain routing, add a reverse proxy in front:

```nginx
# nginx configuration
server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    # Frontend
    location / {
        proxy_pass http://localhost:80;
    }

    # Backend API
    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 4. Update Frontend API URL

The frontend needs to be rebuilt with the production API URL:

```bash
# Rebuild frontend with production API URL
docker build --build-arg VITE_API_URL=https://api.yourdomain.com -t kitly-frontend ./frontend

# Or for Docker Compose, add build args in docker-compose.yml:
```

```yaml
frontend:
  build:
    context: ./frontend
    args:
      VITE_API_URL: https://api.yourdomain.com
```

## Troubleshooting

### Check Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend
docker-compose logs -f frontend
docker-compose logs -f mongodb
```

### Container Issues

```bash
# Check running containers
docker ps

# Inspect container
docker inspect kitly-backend

# Access container shell
docker exec -it kitly-backend sh
docker exec -it kitly-mongodb mongosh
```

### Network Issues

```bash
# Test connectivity
docker exec kitly-backend ping mongodb
docker exec kitly-backend wget -O- http://mongodb:27017
```

### Database Connection Issues

```bash
# Connect to MongoDB
docker exec -it kitly-mongodb mongosh -u admin -p admin123

# Check database
use kitlydb
db.users.find()
```

## Monitoring

### Resource Usage

```bash
# Check resource usage
docker stats

# Specific container
docker stats kitly-backend
```

### Container Health

```bash
# Health status
docker inspect --format='{{json .State.Health}}' kitly-backend | jq
```

## Scaling

Scale backend replicas:

```bash
docker-compose up -d --scale backend=3
```

Add load balancer in `docker-compose.yml`:

```yaml
nginx:
  image: nginx:alpine
  ports:
    - "8080:80"
  volumes:
    - ./nginx-lb.conf:/etc/nginx/nginx.conf
  depends_on:
    - backend
```

## Security Best Practices

1. **Change default passwords** in production
2. **Use secrets management** (Docker Secrets, Vault)
3. **Run containers as non-root** (already configured)
4. **Keep images updated** regularly
5. **Use HTTPS** with valid certificates
6. **Limit container resources**:

```yaml
services:
  backend:
    deploy:
      resources:
        limits:
          cpus: '1'
          memory: 512M
        reservations:
          cpus: '0.5'
          memory: 256M
```

## Cleanup

```bash
# Stop and remove containers
docker-compose down

# Remove all data (warning: destructive)
docker-compose down -v

# Remove images
docker rmi kitly-backend kitly-frontend

# Prune unused resources
docker system prune -a
```
