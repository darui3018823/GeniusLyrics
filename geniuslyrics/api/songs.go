package api

import (
	"context"
	"fmt"
)

func (c *Client) Song(ctx context.Context, id int, textFormat string) (map[string]any, error) {
	return c.get(ctx, fmt.Sprintf("/songs/%d", id), map[string]string{
		"text_format": textFormat,
	})
}

func (c *Client) SongComments(ctx context.Context, id, perPage, page int) (map[string]any, error) {
	return c.get(ctx, fmt.Sprintf("/songs/%d/comments", id), map[string]string{
		"per_page": intParam(perPage),
		"page":     intParam(page),
	})
}
