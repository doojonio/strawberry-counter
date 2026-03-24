# 🍓 Strawberry Counter Application

A full-stack application for counting strawberries with a Go backend and Angular frontend.

## Features

- **Bucket Counting**: Track strawberries in buckets (1 bucket = 50 strawberries)
- **Individual Counting**: Track loose strawberries
- **Password Protection**: Secure editing with password authentication
- **Real-time Updates**: Auto-refresh every 5 seconds
- **Beautiful UI**: Modern, responsive design with gradient cards
- **Visual Display**: See all your strawberries as emojis at the bottom of the page

## Project Structure

```
strawberry-counter/
├── backend/              # Go backend application
│   ├── main.go           # Main server code
│   ├── go.mod            # Go module file
│   ├── Dockerfile        # Backend Docker image
│   └── README.md         # Backend documentation
├── frontend/             # Angular SPA
│   ├── src/
│   │   └── app/
│   │       └── counter/  # Counter component
│   ├── Dockerfile        # Frontend Docker image
│   └── nginx.conf        # Nginx configuration
├── docker-compose.yml    # Docker Compose configuration
└── DOCKER.md            # Docker deployment guide
```

## Setup Instructions

### 🐳 Docker Deployment (Recommended for Production)

The easiest way to deploy the application is using Docker Compose:

```bash
# Build and start all services
docker-compose up -d

# Access the application at http://localhost
```

For detailed Docker instructions, see [DOCKER.md](DOCKER.md).

### Local Development Setup

#### Backend Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```

2. Run the Go server:
   ```bash
   go run main.go
   ```

   The server will start on `http://localhost:8080`

3. Default password: `strawberry123` (stored in `auth.json`)

### Frontend Setup

1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies (if not already done):
   ```bash
   npm install
   ```

3. Start the development server:
   ```bash
   npm start
   ```

   The application will open at `http://localhost:4200`

## Usage

1. **View Counts**: The main page displays:
   - Number of buckets (each = 50 strawberries)
   - Number of individual strawberries
   - Total strawberry count
   - Visual representation with strawberry emojis

2. **Edit Counts**:
   - Click "Edit Count" button
   - Enter password (default: `strawberry123`)
   - Use the +/- buttons to adjust buckets or individual strawberries

## API Endpoints

### GET /api/count
Returns current strawberry count

### POST /api/count/update
Updates strawberry count (requires password in Authorization header)

**Request Body:**
```json
{
  "action": "add_bucket|remove_bucket|add_strawberry|remove_strawberry",
  "amount": 1
}
```

## Configuration

- **Backend Port**: 8080 (configured in `backend/main.go`)
- **Frontend Port**: 4200 (default Angular dev server)
- **Password**: Edit `backend/auth.json` to change
- **Strawberries per Bucket**: Configurable in `backend/strawberry_data.json` (default: 50)

## Data Persistence

- Strawberry counts are stored in `backend/strawberry_data.json`
  - `buckets`: Number of buckets
  - `strawberries`: Number of individual strawberries
  - `strawberriesPerBucket`: How many strawberries per bucket (default: 50)
- Password is stored in `backend/auth.json`
- Both files are created automatically on first run

## Technologies Used

- **Backend**: Go 1.21
- **Frontend**: Angular (latest), TypeScript
- **Styling**: CSS with gradients and animations
- **HTTP Client**: Angular HttpClient with CORS support
- **Deployment**: Docker, Docker Compose, Nginx

## Deployment

### Production Deployment with Docker

```bash
# Start the application
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the application
docker-compose down
```

The application will be available at:
- **Frontend**: http://localhost:4000
- **Backend API**: http://localhost:8080

Data is persisted in a Docker volume, ensuring your strawberry counts survive container restarts.

For more details, see [DOCKER.md](DOCKER.md).
