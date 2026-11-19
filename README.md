# GeniusLyrics

![Go version](https://img.shields.io/badge/go-1.27.4-blue.svg)

This project is a Go port of the Python lyricsgenius library (https://github.com/johnwmillr/LyricsGenius) by John W. Miller.

A Go port of the Python lyricsgenius library. Access the Genius API to search songs, artists, and albums, and scrape lyrics.

## Installation

```sh
go get github.com/darui3018823/geniuslyrics
```

Requires Go 1.27.4 or later.

## Quick Start

```go
package main

import (
	"fmt"
	"log"

	"github.com/daruks/geniuslyrics"
)

func main() {
	client := geniuslyrics.New("GENIUS_ACCESS_TOKEN")

	song, err := client.SearchSong("All Too Well", "Taylor Swift")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(song.Title)

	artist, err := client.SearchArtist("Kendrick Lamar", 10)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(artist.NumSongs())

	album, err := client.SearchAlbum("Blonde", "Frank Ocean")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(album.Name)
}
```

## Features

- Search Genius for songs, artists, and albums.
- Represent songs, artists, albums, release dates, search hits, and track entries with typed Go structs.
- Serialize songs, artists, and albums to JSON.
- Save lyrics as JSON or plain text.
- Normalize search strings and sanitize filenames for cross-platform use.
- Provide utility helpers for predictable default output filenames.

## License

MIT
