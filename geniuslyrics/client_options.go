package geniuslyrics

import (
	"net/http"
	"time"

	"github.com/darui3018823/geniuslyrics/geniuslyrics/api"
)

type Option func(*Genius)

func WithVerbose(verbose bool) Option {
	return func(g *Genius) {
		g.Verbose = verbose
	}
}

func WithRemoveSectionHeaders(remove bool) Option {
	return func(g *Genius) {
		g.RemoveSectionHeaders = remove
	}
}

func WithSkipNonSongs(skip bool) Option {
	return func(g *Genius) {
		g.SkipNonSongs = skip
	}
}

func WithExcludedTerms(terms ...string) Option {
	return func(g *Genius) {
		g.ExcludedTerms = append([]string(nil), terms...)
	}
}

func WithIncludeFeatures(include bool) Option {
	return func(g *Genius) {
		g.IncludeFeatures = include
	}
}

func WithSleepTime(d time.Duration) Option {
	return func(g *Genius) {
		g.apiOptions = append(g.apiOptions, api.WithSleepTime(d))
	}
}

func WithRetries(n int) Option {
	return func(g *Genius) {
		g.apiOptions = append(g.apiOptions, api.WithRetries(n))
	}
}

func WithTimeout(d time.Duration) Option {
	return func(g *Genius) {
		g.apiOptions = append(g.apiOptions, api.WithTimeout(d))
		if d < 0 {
			d = 0
		}
		if g.scraper == nil {
			g.scraper = &lyricsScraper{}
		}
		g.scraper.client = &http.Client{Timeout: d}
	}
}
