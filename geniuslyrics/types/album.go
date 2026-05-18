package types

import (
	"fmt"
	"strings"
)

type Album struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	FullTitle   string       `json:"full_title"`
	URL         string       `json:"url"`
	APIPath     string       `json:"api_path"`
	CoverArtURL string       `json:"cover_art_url"`
	ReleaseDate *ReleaseDate `json:"release_date_components,omitempty"`
	Artist      *ArtistRef   `json:"artist"`
	Tracks      []TrackEntry `json:"tracks"`
}

func (a *Album) String() string {
	if a == nil {
		return ""
	}

	artist := ""
	if a.Artist != nil {
		artist = a.Artist.Name
	}

	switch {
	case artist != "":
		return fmt.Sprintf("%s by %s, %d tracks", a.Name, artist, len(a.Tracks))
	default:
		return fmt.Sprintf("%s, %d tracks", a.Name, len(a.Tracks))
	}
}

func (a *Album) ToJSON(ensureASCII bool) ([]byte, error) {
	return marshalJSON(a, ensureASCII)
}

func (a *Album) ToText() string {
	if a == nil {
		return ""
	}

	var b strings.Builder
	for _, track := range a.Tracks {
		title := ""
		lyrics := ""
		if track.Song != nil {
			title = track.Song.Title
			lyrics = track.Song.Lyrics
		}
		fmt.Fprintf(&b, "Track %d: %s\n%s\n---\n", track.Number, title, lyrics)
	}
	return b.String()
}

func (a *Album) SaveLyrics(filename, ext string, overwrite bool) error {
	if a == nil {
		return nil
	}
	return saveLyrics(
		filename,
		ext,
		overwrite,
		func(e string) string {
			name := a.Name
			if name == "" {
				name = "album"
			}
			return defaultLyricsFilename("album", name, len(a.Tracks), e)
		},
		func() ([]byte, error) { return a.ToJSON(false) },
		a.ToText,
	)
}
