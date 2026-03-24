# 🐳 Docker Deployment Guide

This guide explains how to deploy the Strawberry Counter application using Docker and Docker Compose.

## Prerequisites

- Docker Engine 20.10+
- Docker Compose 2.0+

## Quick Start

### Production Deployment

1. **Build and start all services:**
   ```bash
   docker-compose up -d
   ```

2. **Access the application:**
   - Frontend: http://localhost:4000
   - Backend API: http://localhost:8080

3. **View logs:**
   ```bash
   docker-compose logs -f
   ```

4. **Stop services:**
   ```bash
   docker-compose down
   ```

## Architecture

### Services

#### Backend (Go)
- **Port:** 8080
- **Image:** Multi-stage build with Alpine Linux
- **Volume:** `strawberry-data` mounted at `/app`
- **Files persisted:**
  - `strawberry_data.json` - Counter data
  - `auth.json` - Password configuration

#### Frontend (Angular SSR)
- **Port:** 4000
- **Image:** Multi-stage build (Node.js build + Node.js SSR server)
- **SSR Server:** Angular Universal with Express
- **Features:**
  - Server-Side Rendering
  - API proxy to backend at `/api`
  - Built-in Express server

### Network

- **strawberry-network:** Bridge network connecting frontend and backend
- Internal DNS resolution: `backend:8080`

### Volumes

- **strawberry-data:** Persistent volume for backend data files
  - Location: Docker managed volume
  - Contains: `strawberry_data.json`, `auth.json`

## Configuration

### Change Default Password

1. **Start the containers:**
   ```bash
   docker-compose up -d
   ```

2. **Access the backend container:**
   ```bash
   docker exec -it strawberry-backend sh
   ```

3. **Edit auth.json:**
   ```bash
   vi auth.json
   ```

4. **Or copy a pre-configured file:**
   ```bash
   docker cp auth.json strawberry-backend:/app/auth.json
   ```

### Custom Ports

Edit `docker-compose.yml` to change exposed ports:

```yaml
services:
  frontend:
    ports:
      - "8000:4000"  # Change 8000 to your desired port
  backend:
    ports:
      - "9000:8080"  # Change 9000 to your desired port
```

## Management Commands

### View Container Status
```bash
docker-compose ps
```

### Restart Services
```bash
docker-compose restart
```

### Rebuild Images
```bash
docker-compose build --no-cache
docker-compose up -d
```

### View Backend Logs
```bash
docker-compose logs -f backend
```

### View Frontend Logs
```bash
docker-compose logs -f frontend
```

### Access Backend Shell
```bash
docker exec -it strawberry-backend sh
```

### Backup Data
```bash
docker cp strawberry-backend:/app/strawberry_data.json ./backup/
docker cp strawberry-backend:/app/auth.json ./backup/
```

### Restore Data
```bash
docker cp ./backup/strawberry_data.json strawberry-backend:/app/
docker cp ./backup/auth.json strawberry-backend:/app/
docker-compose restart backend
```

## Volume Management

### Inspect Volume
```bash
docker volume inspect strawberry-counter_strawberry-data
```

### Backup Volume
```bash
docker run --rm -v strawberry-counter_strawberry-data:/data -v $(pwd):/backup alpine tar czf /backup/strawberry-data-backup.tar.gz -C /data .
```

### Restore Volume
```bash
docker run --rm -v strawberry-counter_strawberry-data:/data -v $(pwd):/backup alpine sh -c "cd /data && tar xzf /backup/strawberry-data-backup.tar.gz"
```

### Remove Volume (⚠️ Deletes all data)
```bash
docker-compose down -v
```

## Health Checks

Both services include health checks:

- **Backend:** Checks `/api/count` endpoint every 30s
- **Frontend:** Checks nginx root every 30s

View health status:
```bash
docker-compose ps
```

## Troubleshooting

### Frontend can't connect to backend
```bash
# Check if backend is running
docker-compose ps backend

# Check backend logs
docker-compose logs backend

# Verify network
docker network inspect strawberry-counter_strawberry-network
```

### Data not persisting
```bash
# Verify volume exists
docker volume ls | grep strawberry

# Check volume mount
docker inspect strawberry-backend | grep Mounts -A 10
```

### Permission issues
```bash
# Fix permissions in volume
docker exec -it strawberry-backend sh -c "chmod 644 /app/*.json"
```

## Production Recommendations

1. **Use environment variables for configuration:**
   - Add `.env` file for sensitive data
   - Use Docker secrets for passwords

2. **Enable HTTPS:**
   - Add SSL certificates
   - Configure nginx for HTTPS
   - Use Let's Encrypt with certbot

3. **Resource limits:**
   ```yaml
   services:
     backend:
       deploy:
         resources:
           limits:
             cpus: '0.5'
             memory: 256M
   ```

4. **Monitoring:**
   - Add Prometheus metrics
   - Use Docker stats: `docker stats`

5. **Backup automation:**
   - Schedule regular backups with cron
   - Store backups off-site

## Development vs Production

For development, use the local setup with `npm start` and `go run`.

For production, use Docker Compose as described above for:
- Consistent deployment
- Easy scaling
- Data persistence
- Network isolation
- Health monitoring
