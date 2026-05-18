package types

import (
	"fmt"
	"strings"
)

type Artist struct {
	ID             int     `json:"id"`
	Name           string  `json:"name"`
	URL            string  `json:"url"`
	APIPath        string  `json:"api_path"`
	ImageURL       string  `json:"image_url"`
	HeaderImageURL string  `json:"header_image_url"`
	IsVerified     bool    `json:"is_verified"`
	Songs          []*Song `json:"songs"`
}

func (a *Artist) NumSongs() int {
	if a == nil {
		return 0
	}
	return len(a.Songs)
}

func (a *Artist) AddSong(s *Song, includeFeatures bool) bool {
	if a == nil || s == nil {
		return false
	}

	if !includeFeatures {
		if s.PrimaryArtist == nil || !strings.EqualFold(strings.TrimSpace(s.PrimaryArtist.Name), strings.TrimSpace(a.Name)) {
			return false
		}
	}

	for _, existing := range a.Songs {
		if existing == nil {
			continue
		}
		if s.ID > 0 && existing.ID == s.ID {
			return false
		}
		if s.ID == 0 && strings.EqualFold(strings.TrimSpace(existing.Title), strings.TrimSpace(s.Title)) {
			return false
		}
	}

	a.Songs = append(a.Songs, s)
	return true
}

func (a *Artist) GetSong(id int, title string) *Song {
	if a == nil {
		return nil
	}

	for _, song := range a.Songs {
		if song == nil {
			continue
		}
		if id > 0 && song.ID == id {
			return song
		}
		if id <= 0 && title != "" && strings.EqualFold(strings.TrimSpace(song.Title), strings.TrimSpace(title)) {
			return song
		}
	}
	return nil
}

func (a *Artist) String() string {
	if a == nil {
		return ""
	}
	return fmt.Sprintf("%s, %d songs", a.Name, a.NumSongs())
}

func (a *Artist) ToJSON(ensureASCII bool) ([]byte, error) {
	return marshalJSON(a, ensureASCII)
}

func (a *Artist) ToText() string {
	if a == nil {
		return ""
	}

	var b strings.Builder
	for i, song := range a.Songs {
		if song == nil {
			continue
		}
		if i > 0 && b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(song.ToText())
	}
	return b.String()
}

func (a *Artist) SaveLyrics(filename, ext string, overwrite bool) error {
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
				name = "artist"
			}
			return defaultLyricsFilename("artist", name, a.NumSongs(), e)
		},
		func() ([]byte, error) { return a.ToJSON(false) },
		a.ToText,
	)
}
