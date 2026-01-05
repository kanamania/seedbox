PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE scrape_sources (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    url TEXT NOT NULL UNIQUE,
    type TEXT NOT NULL CHECK (type IN ('rss', 'website')),
    priority INTEGER NOT NULL DEFAULT 1,
    base_category TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE torrents (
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

CREATE TABLE tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    torrent_id INTEGER NOT NULL,
    tag_name TEXT NOT NULL,
    FOREIGN KEY (torrent_id) REFERENCES torrents(id)
);

CREATE TABLE learned_tags (
    tag_name TEXT NOT NULL,
    category TEXT NOT NULL,
    count INTEGER NOT NULL,
    total INTEGER NOT NULL,
    confidence REAL NOT NULL,
    PRIMARY KEY (tag_name, category)
);

CREATE TABLE training_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category TEXT NOT NULL,
    torrent_count INTEGER NOT NULL,
    timestamp INTEGER NOT NULL
);

CREATE TABLE priorities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    level TEXT NOT NULL CHECK (level IN ('source', 'torrent', 'client')),
    item_id INTEGER NOT NULL,
    priority INTEGER NOT NULL
);

CREATE TABLE sync_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    client_id TEXT NOT NULL,
    path TEXT NOT NULL,
    size INTEGER NOT NULL,
    hash TEXT NOT NULL,
    synced_at INTEGER NOT NULL
);

CREATE TABLE download_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    torrent_id INTEGER NOT NULL,
    client_id TEXT NOT NULL,
    downloaded_at INTEGER NOT NULL,
    FOREIGN KEY (torrent_id) REFERENCES torrents(id)
);

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    active INTEGER NOT NULL DEFAULT 1,
    created_at INTEGER NOT NULL
);

CREATE TABLE api_keys (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    api_key TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL,
    active INTEGER NOT NULL DEFAULT 1,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX idx_scrape_sources_url ON scrape_sources(url);
CREATE INDEX idx_torrents_actual_name ON torrents(actual_name);
CREATE INDEX idx_torrents_magnet ON torrents(magnet);
CREATE INDEX idx_torrents_status ON torrents(status);
CREATE INDEX idx_tags_torrent_id ON tags(torrent_id);
CREATE INDEX idx_tags_tag_name ON tags(tag_name);
CREATE INDEX idx_learned_tags_tag_name_category ON learned_tags(tag_name, category);
CREATE INDEX idx_priorities_level_item_id ON priorities(level, item_id);
CREATE INDEX idx_sync_history_client_id_path ON sync_history(client_id, path);
CREATE INDEX idx_download_history_torrent_id_client_id ON download_history(torrent_id, client_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX idx_api_keys_api_key ON api_keys(api_key);
