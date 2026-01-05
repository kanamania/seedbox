# Planning and Implementation

## Architecture

### Overview
The SeedBox system is a client-server architecture built with Go, providing intelligent torrent management, automatic classification, and seamless media syncing.

### High-Level Components

#### Server Components
- **Database Layer**: SQLite with WAL mode for concurrent reads/writes
- **Scraping Engine**: Multi-source scraper using headless Chrome (chromedp) for websites and RSS parsers
- **Classification Engine**: Hybrid classifier combining regex rules, learned tag confidence, and filename patterns
- **Training Module**: Statistical model builder for tag confidence without ML libraries
- **Transmission Controller**: RPC client for managing Transmission daemon
- **Post-Processor**: File verification, 7z archiving, and cleanup
- **Web UI Server**: Management interface using Gin web framework
- **Sync API Server**: HTTPS API for client synchronization with token authentication

#### Client Components
- **Sync Client**: Resumable downloader with HTTP Range support
- **GUI Application**: Cross-platform GUI using Fyne toolkit
- **Media Processor**: Archive verification, extraction, and ffprobe validation

#### Data Flow
1. Scraping sources collect torrents → Classification → Transmission queue
2. Transmission downloads → Post-processing (archive) → Mark complete
3. Client syncs from server → Extracts media if applicable → Local storage

#### Directory Structure
```
/seedbox/
├── cmd/
│   ├── server/
│   │   └── main.go
│   └── client/
│       └── main.go
├── internal/
│   ├── db/
│   │   ├── schema.sql
│   │   └── models.go
│   ├── scraping/
│   │   ├── rss.go
│   │   └── browser.go
│   ├── classification/
│   │   ├── engine.go
│   │   └── training.go
│   ├── transmission/
│   │   └── rpc.go
│   ├── postprocess/
│   │   └── archive.go
│   ├── api/
│   │   ├── handlers.go
│   │   └── middleware.go
│   ├── sync/
│   │   └── client.go
│   └── ui/
│       ├── server/
│       │   └── routes.go
│       └── client/
│           └── gui.go
├── storage/
│   ├── media/
│   │   ├── movies/
│   │   ├── tv/
│   │   ├── music/
│   │   └── porn/
│   ├── books/
│   ├── software/
│   ├── games/
│   ├── documents/
│   └── other/
├── go.mod
├── go.sum
└── README.md
```

#### External Dependencies
- Transmission daemon (external process)
- 7z command-line tool
- ffprobe (ffmpeg)
- SQLite3 (Go driver: github.com/mattn/go-sqlite3)

## Database Schema

### Tables

#### scrape_sources
Stores scraping sources (websites and RSS feeds).

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| id           | INTEGER | PRIMARY KEY         | Auto-increment ID                    |
| url          | TEXT    | NOT NULL, UNIQUE    | Source URL                           |
| type         | TEXT    | NOT NULL            | 'rss' or 'website'                   |
| priority     | INTEGER | NOT NULL, DEFAULT 1 | Source priority (higher = preferred) |
| base_category| TEXT    | NOT NULL            | Default category hint                |
| enabled      | INTEGER | NOT NULL, DEFAULT 1 | 1=enabled, 0=disabled                |
| created_at   | INTEGER | NOT NULL            | Unix timestamp                       |
| updated_at   | INTEGER | NOT NULL            | Unix timestamp                       |

#### torrents
Main torrent records.

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| id           | INTEGER | PRIMARY KEY         | Auto-increment ID                    |
| actual_name  | TEXT    | NOT NULL            | Cleaned torrent name                 |
| magnet       | TEXT    | NOT NULL, UNIQUE    | Magnet link                          |
| category     | TEXT    | NOT NULL            | Classified category                  |
| priority     | INTEGER | NOT NULL, DEFAULT 1 | Torrent priority                     |
| status       | TEXT    | NOT NULL            | 'pending', 'downloading', 'completed', 'archived' |
| transmission_id| INTEGER|                      | Transmission torrent ID              |
| download_dir | TEXT    | NOT NULL            | Full download path                   |
| source_id    | INTEGER |                      | FK to scrape_sources.id              |
| created_at   | INTEGER | NOT NULL            | Unix timestamp                       |
| updated_at   | INTEGER | NOT NULL            | Unix timestamp                       |

#### tags
Extracted tags from torrent names.

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| id           | INTEGER | PRIMARY KEY         | Auto-increment ID                    |
| torrent_id   | INTEGER | NOT NULL            | FK to torrents.id                    |
| tag_name     | TEXT    | NOT NULL            | Tag (e.g., '4K', 'WEB-DL')           |

#### learned_tags
Statistical confidence model for tags.

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| tag_name     | TEXT    | PRIMARY KEY         | Tag name                             |
| category     | TEXT    | NOT NULL            | Associated category                  |
| count        | INTEGER | NOT NULL            | Occurrences in category              |
| total        | INTEGER | NOT NULL            | Total occurrences of tag             |
| confidence   | REAL    | NOT NULL            | count / total                        |

#### training_history
Records of training runs.

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| id           | INTEGER | PRIMARY KEY         | Auto-increment ID                    |
| category     | TEXT    | NOT NULL            | Trained category                     |
| torrent_count| INTEGER | NOT NULL            | Number of torrents used              |
| timestamp    | INTEGER | NOT NULL            | Training completion time             |

#### priorities
Priority levels for processing.

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| id           | INTEGER | PRIMARY KEY         | Auto-increment ID                    |
| level        | TEXT    | NOT NULL            | 'source', 'torrent', 'client'        |
| item_id      | INTEGER | NOT NULL            | ID of prioritized item               |
| priority     | INTEGER | NOT NULL            | Priority value                       |

#### sync_history
Server-side sync records.

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| id           | INTEGER | NOT NULL            | Auto-increment ID                    |
| client_id    | TEXT    | NOT NULL            | Unique client identifier             |
| path         | TEXT    | NOT NULL            | File path on server                  |
| size         | INTEGER | NOT NULL            | File size in bytes                   |
| hash         | TEXT    | NOT NULL            | SHA256 hash                          |
| synced_at    | INTEGER | NOT NULL            | Sync timestamp                       |

#### download_history
Client download records.

| Column       | Type    | Constraints          | Description                          |
|--------------|---------|----------------------|--------------------------------------|
| id           | INTEGER | PRIMARY KEY         | Auto-increment ID                    |
| torrent_id   | INTEGER | NOT NULL            | FK to torrents.id                    |
| client_id    | TEXT    | NOT NULL            | Unique client identifier             |
| downloaded_at| INTEGER | NOT NULL            | Download timestamp                   |

### Indexes
- scrape_sources(url)
- torrents(actual_name)
- torrents(magnet)
- torrents(status)
- tags(torrent_id)
- tags(tag_name)
- learned_tags(tag_name, category)
- priorities(level, item_id)
- sync_history(client_id, path)
- download_history(torrent_id, client_id)

### Foreign Keys
- torrents.source_id REFERENCES scrape_sources(id)
- tags.torrent_id REFERENCES torrents(id)
- download_history.torrent_id REFERENCES torrents(id)
