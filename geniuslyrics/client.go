package geniuslyrics

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"

	"github.com/darui3018823/geniuslyrics/geniuslyrics/api"
	utils "github.com/darui3018823/geniuslyrics/geniuslyrics/internal"
	"github.com/darui3018823/geniuslyrics/geniuslyrics/types"
)

type Genius struct {
	api                  *api.Client
	scraper              *lyricsScraper
	Verbose              bool
	RemoveSectionHeaders bool
	SkipNonSongs         bool
	ExcludedTerms        []string
	IncludeFeatures      bool

	apiOptions []api.ClientOption
}

func New(accessToken string, opts ...Option) *Genius {
	g := &Genius{
		scraper:              newLyricsScraper(defaultScrapeTimeout),
		RemoveSectionHeaders: true,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(g)
		}
	}

	g.api = api.NewClient(accessToken, g.apiOptions...)
	return g
}

func (g *Genius) SearchSong(ctx context.Context, title string, artist string) (*types.Song, error) {
	if err := g.ready(); err != nil {
		return nil, err
	}

	// タイトルのみで検索し artist フィルタはクライアント側で行う。
	// マッチしない場合は title+artist クエリで再試行する。
	queries := []string{strings.TrimSpace(title)}
	if artist != "" {
		queries = append(queries, strings.TrimSpace(title+" "+artist))
	}

	for _, q := range queries {
		resp, err := g.api.Search(ctx, q, 20, 1)
		if err != nil {
			return nil, err
		}

		for _, result := range extractResults(resp) {
			if !resultIsMatch(result, title, artist) {
				continue
			}

			id := intValue(result["id"])
			if id <= 0 {
				return g.hydrateSong(ctx, mapToSong(result))
			}
			return g.SongByID(ctx, id)
		}
	}

	return nil, nil
}

func (g *Genius) SearchArtist(ctx context.Context, name string, maxSongs int, sort types.SortOrder) (*types.Artist, error) {
	if err := g.ready(); err != nil {
		return nil, err
	}

	resp, err := g.api.SearchArtists(ctx, name, 10, 1)
	if err != nil {
		return nil, err
	}

	var artist *types.Artist
	for _, result := range extractResults(resp) {
		if !artistNameMatches(result, name) {
			continue
		}
		artist = mapToArtist(result)
		break
	}
	if artist == nil {
		return nil, nil
	}
	if artist.ID <= 0 {
		return artist, nil
	}

	const perPage = 20
	for page := 1; ; {
		if maxSongs > 0 && artist.NumSongs() >= maxSongs {
			break
		}

		resp, err := g.api.ArtistSongs(ctx, artist.ID, perPage, page, string(sort))
		if err != nil {
			return nil, err
		}

		for _, songData := range mapSlice(resp["songs"]) {
			if maxSongs > 0 && artist.NumSongs() >= maxSongs {
				break
			}
			if g.SkipNonSongs && !resultIsLyrics(songData) {
				continue
			}
			if g.titleExcluded(stringValue(songData["title"])) {
				continue
			}

			songID := intValue(songData["id"])
			var song *types.Song
			if songID > 0 {
				song, err = g.SongByID(ctx, songID)
			} else {
				song, err = g.hydrateSong(ctx, mapToSong(songData))
			}
			if err != nil {
				return nil, err
			}
			artist.AddSong(song, g.IncludeFeatures)
		}

		next := intValue(resp["next_page"])
		if next <= 0 || len(mapSlice(resp["songs"])) == 0 {
			break
		}
		page = next
	}

	return artist, nil
}

func (g *Genius) SearchAlbum(ctx context.Context, name string, artist string) (*types.Album, error) {
	if err := g.ready(); err != nil {
		return nil, err
	}

	resp, err := g.api.SearchAlbums(ctx, strings.TrimSpace(name+" "+artist), 10, 1)
	if err != nil {
		return nil, err
	}

	for _, result := range extractResults(resp) {
		if !albumMatches(result, name, artist) {
			continue
		}

		id := intValue(result["id"])
		if id <= 0 {
			return g.hydrateAlbumTracks(ctx, mapToAlbum(result))
		}
		return g.AlbumByID(ctx, id)
	}

	return nil, nil
}

func (g *Genius) SongByID(ctx context.Context, id int) (*types.Song, error) {
	if err := g.ready(); err != nil {
		return nil, err
	}

	resp, err := g.api.Song(ctx, id, string(types.TextFormatPlain))
	if err != nil {
		return nil, err
	}
	return g.hydrateSong(ctx, mapToSong(entityMap(resp, "song")))
}

func (g *Genius) ArtistByID(ctx context.Context, id int) (*types.Artist, error) {
	if err := g.ready(); err != nil {
		return nil, err
	}

	resp, err := g.api.Artist(ctx, id, string(types.TextFormatPlain))
	if err != nil {
		return nil, err
	}
	return mapToArtist(entityMap(resp, "artist")), nil
}

func (g *Genius) AlbumByID(ctx context.Context, id int) (*types.Album, error) {
	if err := g.ready(); err != nil {
		return nil, err
	}

	resp, err := g.api.Album(ctx, id, string(types.TextFormatPlain))
	if err != nil {
		return nil, err
	}
	return g.hydrateAlbumTracks(ctx, mapToAlbum(entityMap(resp, "album")))
}

func resultIsMatch(result map[string]any, title, artist string) bool {
	if result == nil {
		return false
	}

	cleanTitle := utils.CleanStr(title)
	if cleanTitle != "" && !anyCleanContains(cleanTitle,
		stringValue(result["title"]),
		stringValue(result["title_with_featured"]),
		stringValue(result["full_title"]),
	) {
		return false
	}

	cleanArtist := utils.CleanStr(artist)
	if cleanArtist == "" {
		return true
	}

	// primary_artist と artist_names のみで判定（full_title は含まない）
	primaryArtist := mapValue(result["primary_artist"])
	artistData := mapValue(result["artist"])
	return anyCleanContains(cleanArtist,
		stringValue(result["artist_names"]),
		stringValue(primaryArtist["name"]),
		stringValue(artistData["name"]),
	)
}

func resultIsLyrics(result map[string]any) bool {
	return strings.EqualFold(strings.TrimSpace(stringValue(result["lyrics_state"])), "complete")
}

func mapToSong(data map[string]any) *types.Song {
	if len(data) == 0 {
		return nil
	}

	var song types.Song
	mapToStruct(data, &song)
	if song.AlbumName == "" {
		if album := mapValue(data["album"]); album != nil {
			song.AlbumName = stringValue(album["name"])
		}
	}
	return &song
}

func mapToArtist(data map[string]any) *types.Artist {
	if len(data) == 0 {
		return nil
	}

	var artist types.Artist
	mapToStruct(data, &artist)
	return &artist
}

func mapToAlbum(data map[string]any) *types.Album {
	if len(data) == 0 {
		return nil
	}

	var album types.Album
	mapToStruct(data, &album)
	return &album
}

func (g *Genius) hydrateSong(ctx context.Context, song *types.Song) (*types.Song, error) {
	if song == nil {
		return nil, nil
	}
	if strings.TrimSpace(song.URL) == "" {
		return song, nil
	}

	g.logf("fetching lyrics for %s", song.URL)
	lyrics, err := g.scraper.fetchLyrics(ctx, song.URL, g.RemoveSectionHeaders)
	if err != nil {
		return nil, &api.ScrapeError{URL: song.URL, Err: err}
	}
	song.Lyrics = lyrics
	return song, nil
}

func (g *Genius) hydrateAlbumTracks(ctx context.Context, album *types.Album) (*types.Album, error) {
	if album == nil || album.ID <= 0 {
		return album, nil
	}

	var tracks []types.TrackEntry
	for page := 1; ; {
		resp, err := g.api.AlbumTracks(ctx, album.ID, 50, page)
		if err != nil {
			return nil, err
		}

		trackMaps := mapSlice(resp["tracks"])
		for _, trackData := range trackMaps {
			songData := mapValue(trackData["song"])
			songID := intValue(songData["id"])

			var song *types.Song
			if songID > 0 {
				song, err = g.SongByID(ctx, songID)
			} else {
				song, err = g.hydrateSong(ctx, mapToSong(songData))
			}
			if err != nil {
				return nil, err
			}

			tracks = append(tracks, types.TrackEntry{
				Number: trackNumber(trackData),
				Song:   song,
			})
		}

		next := intValue(resp["next_page"])
		if next <= 0 || len(trackMaps) == 0 {
			break
		}
		page = next
	}

	album.Tracks = tracks
	return album, nil
}

func (g *Genius) ready() error {
	if g == nil {
		return errors.New("genius client is nil")
	}
	if g.api == nil {
		return errors.New("genius API client is nil")
	}
	if g.scraper == nil {
		g.scraper = &lyricsScraper{}
	}
	return nil
}

func (g *Genius) titleExcluded(title string) bool {
	cleanTitle := utils.CleanStr(title)
	for _, term := range g.ExcludedTerms {
		cleanTerm := utils.CleanStr(term)
		if cleanTerm != "" && strings.Contains(cleanTitle, cleanTerm) {
			return true
		}
	}
	return false
}

func (g *Genius) logf(format string, args ...any) {
	if g != nil && g.Verbose {
		log.Printf(format, args...)
	}
}

func artistNameMatches(result map[string]any, name string) bool {
	return anyCleanContains(utils.CleanStr(name), stringValue(result["name"]))
}

func albumMatches(result map[string]any, name, artist string) bool {
	if !anyCleanContains(utils.CleanStr(name), stringValue(result["name"]), stringValue(result["full_title"])) {
		return false
	}
	if strings.TrimSpace(artist) == "" {
		return true
	}

	artistData := mapValue(result["artist"])
	return anyCleanContains(utils.CleanStr(artist),
		stringValue(artistData["name"]),
		stringValue(result["artist_names"]),
		stringValue(result["full_title"]),
	)
}

func anyCleanContains(needle string, candidates ...string) bool {
	if needle == "" {
		return true
	}
	for _, candidate := range candidates {
		cleanCandidate := utils.CleanStr(candidate)
		if cleanCandidate == "" {
			continue
		}
		if cleanCandidate == needle || strings.Contains(cleanCandidate, needle) || strings.Contains(needle, cleanCandidate) {
			return true
		}
	}
	return false
}

func extractResults(resp map[string]any) []map[string]any {
	var results []map[string]any
	for _, hit := range mapSlice(resp["hits"]) {
		if result := hitResult(hit); result != nil {
			results = append(results, result)
		}
	}
	for _, section := range mapSlice(resp["sections"]) {
		for _, hit := range mapSlice(section["hits"]) {
			if result := hitResult(hit); result != nil {
				results = append(results, result)
			}
		}
	}
	return results
}

func hitResult(hit map[string]any) map[string]any {
	if result := mapValue(hit["result"]); result != nil {
		return result
	}
	return hit
}

func entityMap(resp map[string]any, key string) map[string]any {
	return mapValue(resp[key])
}

func mapToStruct(data map[string]any, dst any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, dst)
}

func mapSlice(v any) []map[string]any {
	items, ok := v.([]any)
	if !ok {
		return nil
	}

	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if m := mapValue(item); m != nil {
			out = append(out, m)
		}
	}
	return out
}

func mapValue(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func stringValue(v any) string {
	s, _ := v.(string)
	return s
}

func intValue(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	default:
		return 0
	}
}

func trackNumber(track map[string]any) int {
	if n := intValue(track["number"]); n > 0 {
		return n
	}
	if n := intValue(track["position"]); n > 0 {
		return n
	}
	return 0
}
