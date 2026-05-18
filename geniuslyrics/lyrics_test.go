package geniuslyrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestFetchLyricsFromFixture(t *testing.T) {
	fixture, err := os.ReadFile("testdata/lyrics_page.html")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got == "" {
			t.Error("expected User-Agent header")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	scraper := lyricsScraper{client: server.Client()}
	got, err := scraper.FetchLyrics(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}

	want := "First line\nSecond line\nNested text\n\nHook line"
	if got != want {
		t.Fatalf("FetchLyrics() = %q, want %q", got, want)
	}
}

func TestRemoveSectionHeaders(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "removes verse and chorus headers",
			in:   "[Verse 1]\nLine one\n[Chorus]\nLine two",
			want: "Line one\nLine two",
		},
		{
			name: "collapses excess blank lines",
			in:   "Line one\n\n\n\nLine two",
			want: "Line one\n\nLine two",
		},
		{
			name: "trims surrounding whitespace",
			in:   "\n[Bridge]\nLine\n",
			want: "Line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeSectionHeaders(tt.in); got != tt.want {
				t.Fatalf("removeSectionHeaders(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFetchLyricsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	scraper := lyricsScraper{client: server.Client()}
	if _, err := scraper.FetchLyrics(context.Background(), server.URL); err == nil {
		t.Fatal("expected error for non-2xx response")
	}
}
