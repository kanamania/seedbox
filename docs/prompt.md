Design and implement a **production-grade intelligent seedbox** using **Go (server + client)** and **SQLite**.

---

### 1. Mandatory Tech

* Server & Client: **Go**
* DB: **SQLite (WAL)**
* Torrent: **Transmission (RPC)**
* Scraping: **Headless browser + RSS**
* Compression: **7z (LZMA2, max)**
* Sync: **HTTPS + HTTP Range**
* Media verify: **ffprobe / file inspection**

---

### 2. Directory Structure (Strict, Shared)

```
media/{movies,tv,music,porn}
books/
software/
games/
documents/
other/
```

All torrents MUST be classified **before** adding to Transmission.

---

### 3. Scraping (Multi-Source)

* Scrape from **multiple websites and RSS feeds**
* Each source has:

    * priority
    * base category
    * enable/disable
* Scraping MUST:

    * normalize names
    * extract & store tags (4K, WEB-DL, x265, AAC, etc.)
    * remove tags from actual name
    * classify directory immediately
    * deduplicate by `actual_name`
    * respect source priority

---

### 4. Training & Retraining (Mandatory)

**First Run**

1. Ask user to confirm categories:
   movies, tv, software/apps, ebooks, porn, games, other
2. Collect **1,000 torrents per category**
3. Extract tags
4. Build **learned tag confidence model** (statistical, no ML libs)

**Retraining**

* Web UI must allow:

    * manual retraining per category
    * full retraining
    * reset learned model
* Retraining updates tag confidence and affects future classification only

---

### 5. Classification Engine

Hybrid classifier:

* regex rules
* learned tag confidence
* source hints
* filename patterns

Must run during:

* scraping
* manual add
* client extraction

---

### 6. Prioritization

Three levels:

1. scrape source priority
2. torrent priority
3. client sync/extract priority

Priority affects:

* Transmission queue order
* post-processing order

---

### 7. Server Web UI

Must support:

* manage scrape sources (site + RSS)
* source priority
* manual torrent add (magnet/file)
* category override
* torrent prioritization
* Transmission monitoring
* **training & retraining controls**
* learned tags viewer (confidence)
* storage usage

---

### 8. Transmission Control

Server must:

* add torrents with custom download dirs
* start/stop/remove
* set priority
* monitor completion

---

### 9. Server Post-Processing

On completion:

1. verify files
2. archive with 7z (max)
3. verify archive
4. delete originals only after success
5. mark archived

---

### 10. Sync API (Server)

* HTTPS
* token auth
* resumable downloads (Range)
* full directory mapping
* index endpoint with path, size, hash

---

### 11. Client App (Go GUI)

Client must:

* resumable sync
* show download history
* show active queue + status
* allow priority changes
* mirror server directory structure

---

### 12. Client Media Handling

After download:

* verify archive
* if media:

    * extract
    * verify (ffprobe)
    * delete archive on success
* non-media: keep archive

---

### 13. Database

SQLite stores:

* torrents
* tags
* learned tags (confidence)
* scrape sources
* priorities
* training history
* sync & download history

---

### 14. Quality Rules

* deterministic classification
* idempotent operations
* no duplicates
* no orphan files
* atomic file moves
* crash-safe

---

### 15. Output Required

Provide:

* architecture
* DB schema
* APIs
* real Go code (compilable)
* classification & training logic
* retraining workflow
* client sync & UI structure

No placeholders. No hand-waving.

