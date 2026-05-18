package api

import (
	"context"
	"fmt"
)

func (c *Client) Artist(ctx context.Context, id int, textFormat string) (map[string]any, error) {
	return c.get(ctx, fmt.Sprintf("/artists/%d", id), map[string]string{
		"text_format": textFormat,
	})
}

func (c *Client) ArtistSongs(ctx context.Context, id, perPage, page int, sort string) (map[string]any, error) {
	return c.get(ctx, fmt.Sprintf("/artists/%d/songs", id), map[string]string{
		"per_page": intParam(perPage),
		"page":     intParam(page),
		"sort":     sort,
	})
}

func (c *Client) ArtistAlbums(ctx context.Context, id, perPage, page int) (map[string]any, error) {
	return c.get(ctx, fmt.Sprintf("/artists/%d/albums", id), map[string]string{
		"per_page": intParam(perPage),
		"page":     intParam(page),
	})
}
