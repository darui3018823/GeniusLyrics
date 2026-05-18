package types

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Song struct {
	ID                int          `json:"id"`
	Title             string       `json:"title"`
	FullTitle         string       `json:"full_title"`
	TitleWithFeatured string       `json:"title_with_featured"`
	URL               string       `json:"url"`
	Path              string       `json:"path"`
	Lyrics            string       `json:"lyrics"`
	AlbumName         string       `json:"album_name,omitempty"`
	ReleaseDate       *ReleaseDate `json:"release_date_components,omitempty"`
	ReleaseDateString string       `json:"release_date,omitempty"`
	AnnotationCount   int          `json:"annotation_count"`
	PyongsCount       int          `json:"pyongs_count"`
	HeaderImageURL    string       `json:"header_image_url"`
	SongArtImageURL   string       `json:"song_art_image_url"`
	Artist            string       `json:"artist_names"`
	PrimaryArtist     *ArtistRef   `json:"primary_artist"`
	FeaturedArtists   []ArtistRef  `json:"featured_artists"`
}

func (s *Song) String() string {
	if s == nil {
		return ""
	}

	artist := s.Artist
	if artist == "" && s.PrimaryArtist != nil {
		artist = s.PrimaryArtist.Name
	}

	lyrics := strings.TrimSpace(s.Lyrics)
	if utf8.RuneCountInString(lyrics) > 100 {
		lyrics = string([]rune(lyrics)[:100])
	}

	switch {
	case artist != "" && lyrics != "":
		return fmt.Sprintf("%s by %s\n%s", s.Title, artist, lyrics)
	case artist != "":
		return fmt.Sprintf("%s by %s", s.Title, artist)
	case lyrics != "":
		return fmt.Sprintf("%s\n%s", s.Title, lyrics)
	default:
		return s.Title
	}
}

func (s *Song) ToJSON(ensureASCII bool) ([]byte, error) {
	return marshalJSON(s, ensureASCII)
}

func (s *Song) ToText() string {
	if s == nil {
		return ""
	}
	return s.Lyrics
}

func (s *Song) SaveLyrics(filename, ext string, overwrite bool) error {
	if s == nil {
		return nil
	}
	return saveLyrics(
		filename,
		ext,
		overwrite,
		func(e string) string {
			name := s.Title
			if name == "" {
				name = "lyrics"
			}
			return defaultLyricsFilename("song", name, 0, e)
		},
		func() ([]byte, error) { return s.ToJSON(false) },
		s.ToText,
	)
}
