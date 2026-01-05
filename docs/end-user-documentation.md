# End User Documentation

## Getting Started

### Server Setup

1. Install Go 1.21+ from https://golang.org/dl/

2. Install dependencies:
   - Transmission daemon: `apt install transmission-daemon` (Linux) or download for Windows
   - 7z: Download from https://www.7-zip.org/
   - ffprobe: Install ffmpeg

3. Clone or download the SeedBox project

4. Run `go mod download` to get dependencies

5. Build server: `go build ./cmd/server`

6. Create config.yaml (see README.md)

7. Start Transmission daemon

8. Run `./server`

9. Access web UI at http://localhost:8080

### Initial Training

1. On first run, confirm categories: movies, tv, software/apps, ebooks, porn, games, other

2. The system will collect 1,000 torrents per category

3. Extract tags and build confidence model

4. This may take time depending on sources

### Adding Sources

1. In web UI, go to Sources tab

2. Add RSS feeds or website URLs

3. Set priority and base category

4. Enable the source

### Client Setup

1. Build client: `go build ./cmd/client`

2. Configure server URL and credentials in client config

3. Run `./client`

4. Login with server token

5. Browse files and download

## Usage

### Web UI

- **Dashboard**: View stats and recent activity

- **Sources**: Manage scraping sources

- **Torrents**: View and manage torrents, set priorities

- **Training**: View learned tags, retrain model

### Client GUI

- Login screen

- File browser mirroring server structure

- Download queue with progress

- History of downloads

## Troubleshooting

- If scraping fails, check source URLs and network

- If classification is wrong, manual override or retrain

- For sync issues, check HTTPS and token

## Categories and Classification

Torrents are classified into:

- media/movies

- media/tv

- media/music

- media/porn

- books

- software

- games

- documents

- other

Classification uses regex, learned tags, and source hints.

## Security

- Use HTTPS in production

- Store secrets in config, not code

- Use strong passwords
