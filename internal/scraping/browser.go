package scraping

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"seedbox/internal/classification"
)

func ScrapeWebsite(url string, sourceCategory string, sourceID int, learned map[string]map[string]float64) ([]ScrapedTorrent, error) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var nodes []*cdp.Node
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body"),
		chromedp.Nodes(`a[href*="magnet:"]`, &nodes, chromedp.ByQueryAll),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scrape website: %w", err)
	}

	var torrents []ScrapedTorrent
	for _, node := range nodes {
		href := node.AttributeValue("href")
		if href == "" || !strings.HasPrefix(href, "magnet:") {
			continue
		}

		// Get text content as name
		var text string
		chromedp.Run(ctx, chromedp.TextContent(node.FullXPath(), &text, chromedp.BySearch))
		name := strings.TrimSpace(text)
		if name == "" {
			name = "Unknown"
		}

		actualName, tags := classification.ExtractTags(name)
		category := classification.Classify(actualName, tags, sourceCategory, learned)

		torrent := ScrapedTorrent{
			Name:     actualName,
			Magnet:   href,
			Category: category,
			SourceID: sourceID,
		}
		torrents = append(torrents, torrent)
	}

	return torrents, nil
}
