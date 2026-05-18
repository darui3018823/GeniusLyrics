package api

import (
	"context"
	"fmt"
)

func (c *Client) Album(ctx context.Context, id int, textFormat string) (map[string]any, error) {
	return c.get(ctx, fmt.Sprintf("/albums/%d", id), map[string]string{
		"text_format": textFormat,
	})
}

func (c *Client) AlbumTracks(ctx context.Context, id, perPage, page int) (map[string]any, error) {
	return c.get(ctx, fmt.Sprintf("/albums/%d/tracks", id), map[string]string{
		"per_page": intParam(perPage),
		"page":     intParam(page),
	})
}
