package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/darui3018823/geniuslyrics/geniuslyrics"
	"github.com/darui3018823/geniuslyrics/geniuslyrics/types"
)

type lyricsResult interface {
	ToJSON(ensureASCII bool) ([]byte, error)
	ToText() string
	SaveLyrics(filename, ext string, overwrite bool) error
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("genius", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	token := fs.String("token", "", "Genius API token")
	songTitle := fs.String("song", "", "song title")
	artistName := fs.String("artist", "", "artist name")
	albumName := fs.String("album", "", "album name")
	maxSongs := fs.Int("max-songs", 20, "maximum songs for artist search")
	save := fs.Bool("save", false, "save result to file")
	format := fs.String("format", "json", "output format: json or txt")
	verbose := fs.Bool("verbose", false, "enable verbose logging")

	if err := fs.Parse(args); err != nil {
		return err
	}

	accessToken := strings.TrimSpace(*token)
	if accessToken == "" {
		accessToken = strings.TrimSpace(os.Getenv("GENIUS_TOKEN"))
	}
	if accessToken == "" {
		return errors.New("Genius API token missing; provide -token or set GENIUS_TOKEN")
	}

	outputFormat := strings.ToLower(strings.TrimSpace(*format))
	if outputFormat == "text" {
		outputFormat = "txt"
	}
	if outputFormat != "json" && outputFormat != "txt" {
		return fmt.Errorf("unsupported format %q; use json or txt", *format)
	}

	client := geniuslyrics.New(accessToken, geniuslyrics.WithVerbose(*verbose))
	result, label, err := search(ctx, client, *songTitle, *artistName, *albumName, *maxSongs)
	if err != nil {
		return err
	}
	if result == nil {
		return fmt.Errorf("no %s found", label)
	}

	if *save {
		if err := result.SaveLyrics("", outputFormat, true); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "saved %s as %s\n", label, outputFormat)
		return nil
	}

	switch outputFormat {
	case "json":
		data, err := result.ToJSON(false)
		if err != nil {
			return err
		}
		fmt.Println(string(data))
	case "txt":
		fmt.Println(result.ToText())
	}

	return nil
}

func search(ctx context.Context, client *geniuslyrics.Genius, songTitle, artistName, albumName string, maxSongs int) (lyricsResult, string, error) {
	songTitle = strings.TrimSpace(songTitle)
	artistName = strings.TrimSpace(artistName)
	albumName = strings.TrimSpace(albumName)

	switch {
	case songTitle != "":
		song, err := client.SearchSong(ctx, songTitle, artistName)
		if song == nil {
			return nil, "song", err
		}
		return song, "song", err
	case albumName != "":
		album, err := client.SearchAlbum(ctx, albumName, artistName)
		if album == nil {
			return nil, "album", err
		}
		return album, "album", err
	case artistName != "":
		artist, err := client.SearchArtist(ctx, artistName, maxSongs, types.SortByPopularity)
		if artist == nil {
			return nil, "artist", err
		}
		return artist, "artist", err
	default:
		return nil, "result", errors.New("provide -song, -album, or -artist")
	}
}
