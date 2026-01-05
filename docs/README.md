# SeedBox

Intelligent seedbox server and client in Go.

## Features

- Multi-source scraping (RSS and websites)
- Automatic classification with learned tag confidence
- Transmission integration for torrent management
- Post-processing with 7z archiving
- Resumable client sync with HTTPS
- Web UI for management and training
- Cross-platform client GUI

## Installation

1. Install Go 1.21+
2. Install dependencies: Transmission daemon, 7z, ffprobe
3. Clone repository
4. `go mod download`
5. Build server: `go build ./cmd/server`
6. Build client: `go build ./cmd/client`

## Usage

### Server
1. Configure config.yaml (database, transmission, etc.)
2. Run `./server`
3. Access web UI at http://localhost:8080
4. Add scraping sources
5. Run initial training

### Client
1. Configure server URL and credentials
2. Run `./client`
3. Browse server files
4. Download with resume support

## Configuration

Create config.yaml:

```yaml
database:
  path: ./seedbox.db
transmission:
  rpc_url: http://localhost:9091/transmission/rpc
  username: ""
  password: ""
server:
  port: 8080
  tls_cert: ""
  tls_key: ""
scraping:
  headless: true
storage:
  root: ./storage
```

## Categories

Supported categories: movies, tv, music, porn, books, software, games, documents, other

## Development

- Run tests: `go test ./...`
- Lint: Use ESLint for JS parts (if any), but mostly Go
- Format: `go fmt ./...`
