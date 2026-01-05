package postprocess

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"seedbox/internal/transmission"
)

func ProcessCompletedTorrent(torrentID int, db *sql.DB, transClient *transmission.Client) error {
	// Get torrent from DB
	var torrent struct {
		ID          int
		ActualName  string
		Category    string
		Status      string
		DownloadDir string
	}
	err := db.QueryRow("SELECT id, actual_name, category, status, download_dir FROM torrents WHERE id = ?", torrentID).Scan(
		&torrent.ID, &torrent.ActualName, &torrent.Category, &torrent.Status, &torrent.DownloadDir)
	if err != nil {
		return fmt.Errorf("failed to get torrent from DB: %w", err)
	}

	if torrent.Status != "completed" {
		return fmt.Errorf("torrent not completed")
	}

	// Get files from Transmission
	torrentInfo, err := transClient.GetTorrent(torrentID)
	if err != nil {
		return fmt.Errorf("failed to get torrent info: %w", err)
	}

	files, ok := torrentInfo["files"].([]interface{})
	if !ok {
		return fmt.Errorf("no files in torrent")
	}

	// Verify files exist
	for _, f := range files {
		fileInfo, ok := f.(map[string]interface{})
		if !ok {
			continue
		}
		name, ok := fileInfo["name"].(string)
		if !ok {
			continue
		}
		fullPath := filepath.Join(torrent.DownloadDir, name)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			return fmt.Errorf("file missing: %s", fullPath)
		}
	}

	// Create archive
	storageDir := filepath.Join("storage", torrent.Category)
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		return fmt.Errorf("failed to create storage dir: %w", err)
	}

	archiveName := fmt.Sprintf("%s.7z", torrent.ActualName)
	archivePath := filepath.Join(storageDir, archiveName)

	// Use 7z to archive
	cmd := exec.Command("7z", "a", archivePath, torrent.DownloadDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create archive: %w", err)
	}

	// Remove original files
	if err := os.RemoveAll(torrent.DownloadDir); err != nil {
		return fmt.Errorf("failed to remove original files: %w", err)
	}

	// Remove torrent from Transmission
	if err := transClient.RemoveTorrent(torrentID, true); err != nil {
		return fmt.Errorf("failed to remove torrent: %w", err)
	}

	// Update DB
	_, err = db.Exec("UPDATE torrents SET status = 'archived' WHERE id = ?", torrentID)
	if err != nil {
		return fmt.Errorf("failed to update DB: %w", err)
	}

	return nil
}

func ProcessAllCompleted(db *sql.DB, transClient *transmission.Client) error {
	rows, err := db.Query("SELECT id FROM torrents WHERE status = 'completed'")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
		if err := ProcessCompletedTorrent(id, db, transClient); err != nil {
			// Log error but continue
			fmt.Printf("Error processing torrent %d: %v\n", id, err)
		}
	}
	return rows.Err()
}
