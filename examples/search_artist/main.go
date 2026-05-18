package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/darui3018823/geniuslyrics/geniuslyrics"
	"github.com/darui3018823/geniuslyrics/geniuslyrics/types"
)

func main() {
	token := os.Getenv("GENIUS_TOKEN")
	if token == "" {
		log.Fatal("GENIUS_TOKEN is not set")
	}

	client := geniuslyrics.New(token)
	artist, err := client.SearchArtist(context.Background(), "Kendrick Lamar", 3, types.SortByPopularity)
	if err != nil {
		log.Fatal(err)
	}
	if artist == nil {
		log.Fatal("artist not found")
	}

	fmt.Printf("%s: %d songs\n", artist.Name, artist.NumSongs())
	for _, song := range artist.Songs {
		fmt.Println(song.Title)
	}
}
