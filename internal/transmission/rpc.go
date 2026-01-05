package transmission

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	URL         string
	SessionID   string
	HTTPClient  *http.Client
}

type RPCRequest struct {
	Method    string      `json:"method"`
	Arguments interface{} `json:"arguments,omitempty"`
	Tag       int         `json:"tag,omitempty"`
}

type RPCResponse struct {
	Result    string      `json:"result"`
	Arguments interface{} `json:"arguments,omitempty"`
	Tag       int         `json:"tag,omitempty"`
}

func NewClient(url string) *Client {
	return &Client{
		URL: url,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) doRequest(method string, args interface{}) (*RPCResponse, error) {
	reqBody := RPCRequest{
		Method:    method,
		Arguments: args,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.SessionID != "" {
		req.Header.Set("X-Transmission-Session-Id", c.SessionID)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 409 {
		// Get session ID
		c.SessionID = resp.Header.Get("X-Transmission-Session-Id")
		return c.doRequest(method, args)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP error: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var rpcResp RPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return nil, err
	}

	if rpcResp.Result != "success" {
		return nil, fmt.Errorf("RPC error: %s", rpcResp.Result)
	}

	return &rpcResp, nil
}

func (c *Client) AddTorrent(magnet string, downloadDir string) (int, error) {
	args := map[string]interface{}{
		"filename":    magnet,
		"download-dir": downloadDir,
	}
	resp, err := c.doRequest("torrent-add", args)
	if err != nil {
		return 0, err
	}

	// Parse response to get ID
	var result struct {
		TorrentAdded struct {
			ID int `json:"id"`
		} `json:"torrent-added,omitempty"`
		TorrentDuplicate struct {
			ID int `json:"id"`
		} `json:"torrent-duplicate,omitempty"`
	}
	if err := json.Unmarshal(resp.Arguments.([]byte), &result); err != nil {
		return 0, err
	}
	if result.TorrentAdded.ID != 0 {
		return result.TorrentAdded.ID, nil
	}
	if result.TorrentDuplicate.ID != 0 {
		return result.TorrentDuplicate.ID, nil
	}
	return 0, fmt.Errorf("failed to add torrent")
}

func (c *Client) GetTorrent(id int) (map[string]interface{}, error) {
	args := map[string]interface{}{
		"ids": []int{id},
		"fields": []string{"id", "name", "status", "percentDone", "downloadDir", "files"},
	}
	resp, err := c.doRequest("torrent-get", args)
	if err != nil {
		return nil, err
	}

	var result struct {
		Torrents []map[string]interface{} `json:"torrents"`
	}
	if err := json.Unmarshal(resp.Arguments.([]byte), &result); err != nil {
		return nil, err
	}
	if len(result.Torrents) == 0 {
		return nil, fmt.Errorf("torrent not found")
	}
	return result.Torrents[0], nil
}

func (c *Client) RemoveTorrent(id int, deleteLocalData bool) error {
	args := map[string]interface{}{
		"ids": []int{id},
		"delete-local-data": deleteLocalData,
	}
	_, err := c.doRequest("torrent-remove", args)
	return err
}

func (c *Client) ListTorrents() ([]map[string]interface{}, error) {
	args := map[string]interface{}{
		"fields": []string{"id", "name", "status", "percentDone", "downloadDir"},
	}
	resp, err := c.doRequest("torrent-get", args)
	if err != nil {
		return nil, err
	}

	var result struct {
		Torrents []map[string]interface{} `json:"torrents"`
	}
	if err := json.Unmarshal(resp.Arguments.([]byte), &result); err != nil {
		return nil, err
	}
	return result.Torrents, nil
}
