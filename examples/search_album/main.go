package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/darui3018823/geniuslyrics/geniuslyrics"
)

func main() {
	token := os.Getenv("GENIUS_TOKEN")
	if token == "" {
		log.Fatal("GENIUS_TOKEN is not set")
	}

	client := geniuslyrics.New(token)
	album, err := client.SearchAlbum(context.Background(), "DAMN.", "Kendrick Lamar")
	if err != nil {
		log.Fatal(err)
	}
	if album == nil {
		log.Fatal("album not found")
	}

	fmt.Printf("%s: %d tracks\n", album.Name, len(album.Tracks))
	for _, track := range album.Tracks {
		if track.Song != nil {
			fmt.Printf("%d. %s\n", track.Number, track.Song.Title)
		}
	}
}
