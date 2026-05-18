package geniuslyrics

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

const browserUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

var (
	sectionHeaderRE  = regexp.MustCompile(`(?m)^[ \t]*\[[^\]\n]+\][ \t]*(?:\r?\n)?`)
	excessNewlinesRE = regexp.MustCompile(`\n{3,}`)
	lyricsContainers = `div[data-lyrics-container="true"]`
)

const defaultScrapeTimeout = 10 * time.Second

type lyricsScraper struct {
	client *http.Client
}

func newLyricsScraper(timeout time.Duration) *lyricsScraper {
	if timeout <= 0 {
		timeout = defaultScrapeTimeout
	}
	return &lyricsScraper{client: &http.Client{Timeout: timeout}}
}

func (s lyricsScraper) FetchLyrics(ctx context.Context, songURL string) (string, error) {
	return s.fetchLyrics(ctx, songURL, true)
}

func (s lyricsScraper) fetchLyrics(ctx context.Context, songURL string, stripSectionHeaders bool) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, songURL, nil)
	if err != nil {
		return "", fmt.Errorf("create lyrics request: %w", err)
	}
	req.Header.Set("User-Agent", browserUserAgent)

	client := s.client
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch lyrics: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("fetch lyrics: unexpected HTTP status %s", resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", fmt.Errorf("parse lyrics HTML: %w", err)
	}

	var b strings.Builder
	doc.Find(lyricsContainers).Each(func(i int, sel *goquery.Selection) {
		if i > 0 && b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
			b.WriteByte('\n')
		}
		for _, node := range sel.Nodes {
			appendLyricsNode(&b, node.FirstChild)
		}
	})

	lyrics := strings.TrimSpace(b.String())
	if stripSectionHeaders {
		lyrics = removeSectionHeaders(lyrics)
	}
	return lyrics, nil
}

func appendLyricsNode(b *strings.Builder, node *html.Node) {
	for n := node; n != nil; n = n.NextSibling {
		switch n.Type {
		case html.TextNode:
			b.WriteString(n.Data)
		case html.ElementNode:
			if n.Data == "br" {
				b.WriteByte('\n')
				continue
			}
			if attrValue(n, "data-exclude-from-selection") == "true" {
				continue
			}
			appendLyricsNode(b, n.FirstChild)
		}
	}
}

func attrValue(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func removeSectionHeaders(lyrics string) string {
	lyrics = sectionHeaderRE.ReplaceAllString(lyrics, "")
	lyrics = excessNewlinesRE.ReplaceAllString(lyrics, "\n\n")
	return strings.TrimSpace(lyrics)
}
