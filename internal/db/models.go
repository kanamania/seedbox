package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type ScrapeSource struct {
    ID           int    `json:"id"`
    URL          string `json:"url"`
    Type         string `json:"type"`
    Priority     int    `json:"priority"`
    BaseCategory string `json:"base_category"`
    Enabled      bool   `json:"enabled"`
    CreatedAt    int64  `json:"created_at"`
    UpdatedAt    int64  `json:"updated_at"`
}

type Torrent struct {
    ID             int    `json:"id"`
    ActualName     string `json:"actual_name"`
    Magnet         string `json:"magnet"`
    Category       string `json:"category"`
    Priority       int    `json:"priority"`
    Status         string `json:"status"`
    TransmissionID *int   `json:"transmission_id"`
    DownloadDir    string `json:"download_dir"`
    SourceID       *int   `json:"source_id"`
    CreatedAt      int64  `json:"created_at"`
    UpdatedAt      int64  `json:"updated_at"`
}

type Tag struct {
    ID        int    `json:"id"`
    TorrentID int    `json:"torrent_id"`
    TagName   string `json:"tag_name"`
}

type LearnedTag struct {
    TagName    string  `json:"tag_name"`
    Category   string  `json:"category"`
    Count      int     `json:"count"`
    Total      int     `json:"total"`
    Confidence float64 `json:"confidence"`
}

type TrainingHistory struct {
    ID           int    `json:"id"`
    Category     string `json:"category"`
    TorrentCount int    `json:"torrent_count"`
    Timestamp    int64  `json:"timestamp"`
}

type Priority struct {
    ID       int    `json:"id"`
    Level    string `json:"level"`
    ItemID   int    `json:"item_id"`
    Priority int    `json:"priority"`
}

type SyncHistory struct {
    ID        int    `json:"id"`
    ClientID  string `json:"client_id"`
    Path      string `json:"path"`
    Size      int64  `json:"size"`
    Hash      string `json:"hash"`
    SyncedAt  int64  `json:"synced_at"`
}

type DownloadHistory struct {
    ID           int    `json:"id"`
    TorrentID    int    `json:"torrent_id"`
    ClientID     string `json:"client_id"`
    DownloadedAt int64  `json:"downloaded_at"`
}

type User struct {
    ID           int    `json:"id"`
    Email        string `json:"email"`
    PasswordHash string `json:"password_hash"`
    Active       bool   `json:"active"`
    CreatedAt    int64  `json:"created_at"`
}

type ApiKey struct {
    ID        int    `json:"id"`
    UserID    int    `json:"user_id"`
    ApiKey    string `json:"api_key"`
    CreatedAt int64  `json:"created_at"`
    Active    bool   `json:"active"`
}

func InitDB(dbPath string) (*sql.DB, error) {
    db, err := sql.Open("sqlite", dbPath)
    if err != nil {
        return nil, err
    }
    if err = db.Ping(); err != nil {
        return nil, err
    }
    // Enable WAL and foreign keys
    _, err = db.Exec("PRAGMA journal_mode = WAL; PRAGMA foreign_keys = ON;")
    if err != nil {
        return nil, err
    }
    return db, nil
}

func Migrate(db *sql.DB) error {
    schema := `
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS scrape_sources (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    url TEXT NOT NULL UNIQUE,
    type TEXT NOT NULL CHECK (type IN ('rss', 'website')),
    priority INTEGER NOT NULL DEFAULT 1,
    base_category TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS torrents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    actual_name TEXT NOT NULL,
    magnet TEXT NOT NULL UNIQUE,
    category TEXT NOT NULL,
    priority INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL CHECK (status IN ('pending', 'downloading', 'completed', 'archived')),
    transmission_id INTEGER,
    download_dir TEXT NOT NULL,
    source_id INTEGER,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    FOREIGN KEY (source_id) REFERENCES scrape_sources(id)
);

CREATE TABLE IF NOT EXISTS tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    torrent_id INTEGER NOT NULL,
    tag_name TEXT NOT NULL,
    FOREIGN KEY (torrent_id) REFERENCES torrents(id)
);

CREATE TABLE IF NOT EXISTS learned_tags (
    tag_name TEXT NOT NULL,
    category TEXT NOT NULL,
    count INTEGER NOT NULL,
    total INTEGER NOT NULL,
    confidence REAL NOT NULL,
    PRIMARY KEY (tag_name, category)
);

CREATE TABLE IF NOT EXISTS training_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category TEXT NOT NULL,
    torrent_count INTEGER NOT NULL,
    timestamp INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS priorities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    level TEXT NOT NULL CHECK (level IN ('source', 'torrent', 'client')),
    item_id INTEGER NOT NULL,
    priority INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sync_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    client_id TEXT NOT NULL,
    path TEXT NOT NULL,
    size INTEGER NOT NULL,
    hash TEXT NOT NULL,
    synced_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS download_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    torrent_id INTEGER NOT NULL,
    client_id TEXT NOT NULL,
    downloaded_at INTEGER NOT NULL,
    FOREIGN KEY (torrent_id) REFERENCES torrents(id)
);

CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    active INTEGER NOT NULL DEFAULT 1,
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS api_keys (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    api_key TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL,
    active INTEGER NOT NULL DEFAULT 1,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX IF NOT EXISTS idx_scrape_sources_url ON scrape_sources(url);
CREATE INDEX IF NOT EXISTS idx_torrents_actual_name ON torrents(actual_name);
CREATE INDEX IF NOT EXISTS idx_torrents_magnet ON torrents(magnet);
CREATE INDEX IF NOT EXISTS idx_torrents_status ON torrents(status);
CREATE INDEX IF NOT EXISTS idx_tags_torrent_id ON tags(torrent_id);
CREATE INDEX IF NOT EXISTS idx_tags_tag_name ON tags(tag_name);
CREATE INDEX IF NOT EXISTS idx_learned_tags_tag_name_category ON learned_tags(tag_name, category);
CREATE INDEX IF NOT EXISTS idx_priorities_level_item_id ON priorities(level, item_id);
CREATE INDEX IF NOT EXISTS idx_sync_history_client_id_path ON sync_history(client_id, path);
CREATE INDEX IF NOT EXISTS idx_download_history_torrent_id_client_id ON download_history(torrent_id, client_id);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_api_key ON api_keys(api_key);
`
    _, err := db.Exec(schema)
    return err
}
