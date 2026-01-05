# API Specifications

## Sync API (HTTPS, Token Auth)

Base URL: https://server:port/api/v1

Authentication: Bearer token in Authorization header.

### POST /auth/register
Register a new user.

Request:
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response:
```json
{
  "success": true,
  "message": "User registered"
}
```

### POST /auth/login
Authenticate user and get token.

Request:
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response:
```json
{
  "success": true,
  "data": {
    "token": "jwt_token"
  }
}
```

### GET /index
Get file index with metadata.

Response:
```json
{
  "files": [
    {
      "path": "/media/movies/movie.7z",
      "size": 1234567890,
      "hash": "sha256_hash",
      "modified": 1234567890
    }
  ]
}
```

### GET /files/:id/download
Download file with transfer token.

Headers: Transfer-Token: transfer_jwt_token

Response: Binary file data.

### POST /files/:id/download/token
Get download token for a file.

Requires auth. Returns a JWT token for downloading the file.

Response:
```json
{
  "success": true,
  "data": {
    "token": "transfer_jwt_token"
  }
}
```

### POST /files/:id/download/refresh
Refresh download token.

Requires auth. Send current token to get a new one with extended expiry.

Request:
```json
{
  "token": "current_transfer_token"
}
```

Response:
```json
{
  "success": true,
  "data": {
    "token": "new_transfer_jwt_token"
  }
}
```

### GET /stats
Get server statistics.

Response:
```json
{
  "success": true,
  "data": {
    "uptime": "1h30m45s",
    "memory_alloc": 123456789,
    "memory_sys": 234567890,
    "disk_free": 123456789012,
    "torrent_count": 1234,
    "source_count": 56
  }
}
```

## Web UI API (Internal, Session Auth)

Base URL: http://localhost:port/ui/api

### GET /dashboard
Dashboard data: stats, recent activity.

Response:
```json
{
  "stats": {
    "total_torrents": 1234,
    "downloading": 5,
    "storage_used": "500GB"
  },
  "recent": [...]
}
```

### GET /sources
List scraping sources.

Response:
```json
{
  "sources": [
    {
      "id": 1,
      "url": "https://example.com/rss",
      "type": "rss",
      "priority": 1,
      "base_category": "movies",
      "enabled": true
    }
  ]
}
```

### POST /sources
Add new source.

Request: Same as above object.

### PUT /sources/{id}
Update source.

### DELETE /sources/{id}
Delete source.

### POST /torrents
Add manual torrent.

Request:
```json
{
  "magnet": "magnet:...",
  "category_override": "movies"  // optional
}
```

### GET /torrents
List torrents with filters.

Query: status=downloading, category=movies, limit=20, offset=0

Response: Array of torrent objects.

### PUT /torrents/{id}/priority
Update priority.

Request: {"priority": 5}

### GET /training/tags
View learned tags confidence.

Response:
```json
{
  "tags": [
    {
      "tag": "4K",
      "categories": {
        "movies": 0.85,
        "tv": 0.15
      }
    }
  ]
}
```

### POST /training/retrain
Trigger retraining.

Request:
```json
{
  "category": "movies",  // optional, null for full
  "reset": false
}
```

Response: {"job_id": "uuid"}

### GET /training/history
Training history.

Response: Array of training_history objects.
