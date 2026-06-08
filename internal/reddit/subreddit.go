package reddit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// SubredditInfo fetches a subreddit's metadata (about).
func (c *Client) SubredditInfo(ctx context.Context, name string) (*Subreddit, error) {
	if name == "" {
		return nil, fmt.Errorf("subreddit name required")
	}
	path := fmt.Sprintf("/r/%s/about", url.PathEscape(name))

	q := url.Values{}
	q.Set("raw_json", "1")

	var raw thing
	if err := c.getJSON(ctx, path, q, &raw); err != nil {
		return nil, fmt.Errorf("info r/%s: %w", name, err)
	}
	if raw.Kind != KindSubreddit {
		return nil, fmt.Errorf("unexpected type %q for r/%s", raw.Kind, name)
	}
	var sd subredditData
	if err := json.Unmarshal(raw.Data, &sd); err != nil {
		return nil, fmt.Errorf("decoding info r/%s: %w", name, err)
	}
	s := sd.toSubreddit()
	return &s, nil
}
