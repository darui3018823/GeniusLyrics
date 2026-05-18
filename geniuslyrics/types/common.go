package types

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	utils "github.com/darui3018823/geniuslyrics/geniuslyrics/internal"
)

// TextFormat controls how Genius text payloads are requested or represented.
type TextFormat string

const (
	TextFormatDom      TextFormat = "dom"
	TextFormatHTML     TextFormat = "html"
	TextFormatMarkdown TextFormat = "markdown"
	TextFormatPlain    TextFormat = "plain"
)

// SortOrder controls song ordering when requesting an artist catalog.
type SortOrder string

const (
	SortByTitle      SortOrder = "title"
	SortByPopularity SortOrder = "popularity"
)

type ReleaseDate struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type ArtistRef struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	URL            string `json:"url"`
	APIPath        string `json:"api_path"`
	ImageURL       string `json:"image_url,omitempty"`
	HeaderImageURL string `json:"header_image_url,omitempty"`
}

type TrackEntry struct {
	Number int   `json:"number"`
	Song   *Song `json:"song"`
}

type SearchHit struct {
	Index  string         `json:"index"`
	Type   string         `json:"type"`
	Result map[string]any `json:"result"`
}

func marshalJSON(v any, ensureASCII bool) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	if ensureASCII {
		data = escapeNonASCII(data)
	}
	return data, nil
}

func escapeNonASCII(data []byte) []byte {
	var out bytes.Buffer
	for _, r := range string(data) {
		if r <= 0x7f {
			out.WriteRune(r)
			continue
		}
		if r <= 0xffff {
			fmt.Fprintf(&out, "\\u%04x", r)
			continue
		}
		for _, s := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&out, "\\u%04x", s)
		}
	}
	return out.Bytes()
}

func saveLyrics(filename, ext string, overwrite bool, defaultName func(string) string, jsonData func() ([]byte, error), textData func() string) error {
	normalizedExt := normalizeExt(ext, filename)
	if normalizedExt == "" {
		normalizedExt = "txt"
	}
	if normalizedExt != "json" && normalizedExt != "txt" {
		return fmt.Errorf("unsupported lyrics file extension %q", normalizedExt)
	}

	if strings.TrimSpace(filename) == "" {
		filename = defaultName(normalizedExt)
	} else {
		filename = ensureFileExtension(filename, normalizedExt)
	}

	var data []byte
	var err error
	switch normalizedExt {
	case "json":
		data, err = jsonData()
	case "txt":
		data = []byte(textData())
	}
	if err != nil {
		return err
	}

	return writeFile(filename, data, overwrite)
}

func normalizeExt(ext, filename string) string {
	normalized := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
	if normalized != "" {
		if normalized == "text" {
			return "txt"
		}
		return normalized
	}
	fileExt := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), ".")
	if fileExt == "text" {
		return "txt"
	}
	return fileExt
}

func ensureFileExtension(filename, ext string) string {
	if ext == "" {
		return filename
	}
	if strings.EqualFold(strings.TrimPrefix(filepath.Ext(filename), "."), ext) {
		return filename
	}
	return filename + "." + ext
}

func writeFile(filename string, data []byte, overwrite bool) error {
	if strings.TrimSpace(filename) == "" {
		return errors.New("filename cannot be empty")
	}

	cleanName := sanitizeFilePath(filename)
	parent := filepath.Dir(cleanName)
	if parent != "." && parent != "" {
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return err
		}
	}

	flag := os.O_WRONLY | os.O_CREATE
	if overwrite {
		flag |= os.O_TRUNC
	} else {
		flag |= os.O_EXCL
	}

	f, err := os.OpenFile(cleanName, flag, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(data)
	return err
}

func sanitizeFilePath(filename string) string {
	dir := filepath.Dir(filename)
	base := utils.SanitizeFilename(filepath.Base(filename))
	if base == "" {
		base = "lyrics"
	}
	if dir == "." || dir == "" {
		return base
	}
	return filepath.Join(dir, base)
}

func defaultLyricsFilename(prefix, name string, n int, ext string) string {
	return utils.DefaultFilename(prefix, name, n, ext)
}
