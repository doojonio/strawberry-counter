# Strawberry Counter Backend

A simple Go application that counts strawberries using buckets (1 bucket = 50 strawberries) and individual strawberries.

## Features

- Count strawberries by buckets and individual units
- Password-protected editing
- Data persistence in JSON files
- RESTful API

## Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```

2. Run the application:
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:8080`

## API Endpoints

### GET /api/count
Get current strawberry count.

**Response:**
```json
{
  "buckets": 2,
  "strawberries": 15,
  "totalStrawberries": 115
}
```

### POST /api/count/update
Update strawberry count (requires password).

**Headers:**
```
Authorization: Bearer <password>
```

**Request Body:**
```json
{
  "action": "add_bucket|remove_bucket|add_strawberry|remove_strawberry|set_buckets|set_strawberries",
  "amount": 1
}
```

## Configuration Files

- `strawberry_data.json` - Stores the current count
- `auth.json` - Stores the password (default: "strawberry123")

## Default Password

The default password is `strawberry123`. You can change it by editing the `auth.json` file.
