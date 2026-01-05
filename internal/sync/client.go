package sync

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type SyncClient struct {
	ServerURL string
	Token     string
	ClientID  string
	Client    *http.Client
}

func NewSyncClient(serverURL, token, clientID string) *SyncClient {
	return &SyncClient{
		ServerURL: serverURL,
		Token:     token,
		ClientID:  clientID,
		Client:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (sc *SyncClient) DownloadFile(fileID int, localPath string) error {
	url := fmt.Sprintf("%s/api/v1/files/%d/download", sc.ServerURL, fileID)

	// Check if partial download exists
	tempPath := localPath + ".tmp"
	var start int64 = 0
	if info, err := os.Stat(tempPath); err == nil {
		start = info.Size()
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+sc.Token)
	if start > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", start))
	}

	resp, err := sc.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("HTTP error: %s", resp.Status)
	}

	flags := os.O_CREATE | os.O_WRONLY
	if start > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}

	file, err := os.OpenFile(tempPath, flags, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return err
	}

	// Check if complete
	contentLength := resp.Header.Get("Content-Length")
	if contentLength != "" {
		total, _ := strconv.ParseInt(contentLength, 10, 64)
		if start+resp.ContentLength >= total {
			// Rename to final
			return os.Rename(tempPath, localPath)
		}
	} else {
		// Assume complete if no range
		return os.Rename(tempPath, localPath)
	}

	return nil
}

func (sc *SyncClient) ListFiles(page, limit int, category string) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("%s/api/v1/files?page=%d&limit=%d", sc.ServerURL, page, limit)
	if category != "" {
		url += "&category=" + category
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+sc.Token)

	resp, err := sc.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %s", resp.Status)
	}

	// Parse JSON
	var result struct {
		Success bool                   `json:"success"`
		Data    []map[string]interface{} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if !result.Success {
		return nil, fmt.Errorf("API error")
	}

	return result.Data, nil
}
