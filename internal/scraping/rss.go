package scraping

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
	"seedbox/internal/classification"
)

type ScrapedTorrent struct {
	Name     string
	Magnet   string
	Category string
	SourceID int
}

func ScrapeRSS(url string, sourceCategory string, sourceID int, learned map[string]map[string]float64) ([]ScrapedTorrent, error) {
	fp := gofeed.NewParser()
	fp.Client = &http.Client{Timeout: 10 * time.Second}

	feed, err := fp.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSS feed: %w", err)
	}

	var torrents []ScrapedTorrent
	for _, item := range feed.Items {
		if item.Title == "" || item.Link == "" {
			continue
		}

		name := strings.TrimSpace(item.Title)
		magnet := extractMagnet(item.Link)
		if magnet == "" {
			continue
		}

		actualName, tags := classification.ExtractTags(name)
		category := classification.Classify(actualName, tags, sourceCategory, learned)

		torrent := ScrapedTorrent{
			Name:     actualName,
			Magnet:   magnet,
			Category: category,
			SourceID: sourceID,
		}
		torrents = append(torrents, torrent)
	}

	return torrents, nil
}

func extractMagnet(link string) string {
	// Assume the link is the magnet URI
	if strings.HasPrefix(link, "magnet:") {
		return link
	}
	return ""
}

func ScrapeAllSources(db *sql.DB) ([]ScrapedTorrent, error) {
	learned, err := classification.LoadLearned(db)
	if err != nil {
		return nil, fmt.Errorf("failed to load learned data: %w", err)
	}

	rows, err := db.Query("SELECT id, url, type, base_category FROM scrape_sources WHERE enabled = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allTorrents []ScrapedTorrent
	for rows.Next() {
		var id int
		var url, typ, baseCat string
		if err := rows.Scan(&id, &url, &typ, &baseCat); err != nil {
			return nil, err
		}

		var torrents []ScrapedTorrent
		switch typ {
		case "rss":
			torrents, err = ScrapeRSS(url, baseCat, id, learned)
		case "website":
			torrents, err = ScrapeWebsite(url, baseCat, id, learned)
		}
		if err != nil {
			// Log error but continue
			continue
		}
		allTorrents = append(allTorrents, torrents...)
	}

	return allTorrents, rows.Err()
}
