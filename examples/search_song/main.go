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
	song, err := client.SearchSong(context.Background(), "Bohemian Rhapsody", "Queen")
	if err != nil {
		log.Fatal(err)
	}
	if song == nil {
		log.Fatal("song not found")
	}

	fmt.Printf("%s by %s\n", song.Title, song.Artist)
	fmt.Println(song.Lyrics)
}
