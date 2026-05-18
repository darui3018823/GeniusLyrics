package geniuslyrics_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/darui3018823/geniuslyrics/geniuslyrics"
	"github.com/darui3018823/geniuslyrics/geniuslyrics/types"
)

func integrationClient(t *testing.T) (*geniuslyrics.Genius, context.Context) {
	t.Helper()

	token := os.Getenv("GENIUS_TOKEN")
	if token == "" {
		t.Skip("GENIUS_TOKEN is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)

	return geniuslyrics.New(token), ctx
}

func TestSearchSong_Integration(t *testing.T) {
	client, ctx := integrationClient(t)

	song, err := client.SearchSong(ctx, "Bohemian Rhapsody", "Queen")
	if err != nil {
		t.Fatalf("SearchSong returned error: %v", err)
	}
	if song == nil {
		t.Fatal("SearchSong returned nil song")
	}
	if strings.TrimSpace(song.Lyrics) == "" {
		t.Fatal("expected non-empty lyrics")
	}
}

func TestSearchArtist_Integration(t *testing.T) {
	client, ctx := integrationClient(t)

	artist, err := client.SearchArtist(ctx, "Kendrick Lamar", 3, types.SortByPopularity)
	if err != nil {
		t.Fatalf("SearchArtist returned error: %v", err)
	}
	if artist == nil {
		t.Fatal("SearchArtist returned nil artist")
	}
	if len(artist.Songs) == 0 {
		t.Fatal("expected artist songs")
	}
	if len(artist.Songs) > 3 {
		t.Fatalf("expected at most 3 songs, got %d", len(artist.Songs))
	}
}

func TestAlbumByID_Integration(t *testing.T) {
	client, ctx := integrationClient(t)

	album, err := client.AlbumByID(ctx, 337082)
	if err != nil {
		t.Fatalf("AlbumByID returned error: %v", err)
	}
	if album == nil {
		t.Fatal("AlbumByID returned nil album")
	}
	if album.ID != 337082 {
		t.Fatalf("expected album ID 337082, got %d", album.ID)
	}
	if len(album.Tracks) == 0 {
		t.Fatal("expected album tracks")
	}
}
