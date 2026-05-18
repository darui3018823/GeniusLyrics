package api

import (
	"context"
)

func (c *Client) Search(ctx context.Context, query string, perPage, page int) (map[string]any, error) {
	return c.get(ctx, "/search", map[string]string{
		"q":        query,
		"per_page": intParam(perPage),
		"page":     intParam(page),
	})
}

func (c *Client) SearchSongs(ctx context.Context, query string, perPage, page int) (map[string]any, error) {
	return c.getPublic(ctx, "/search/song", map[string]string{
		"q":        query,
		"per_page": intParam(perPage),
		"page":     intParam(page),
	})
}

func (c *Client) SearchArtists(ctx context.Context, query string, perPage, page int) (map[string]any, error) {
	return c.getPublic(ctx, "/search/artist", map[string]string{
		"q":        query,
		"per_page": intParam(perPage),
		"page":     intParam(page),
	})
}

func (c *Client) SearchAlbums(ctx context.Context, query string, perPage, page int) (map[string]any, error) {
	return c.getPublic(ctx, "/search/album", map[string]string{
		"q":        query,
		"per_page": intParam(perPage),
		"page":     intParam(page),
	})
}
