package reddit

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

const (
	minInterval     = 5 * time.Second
	defaultInterval = 30 * time.Second
)

// WatchOptions parameterizes Watch.
type WatchOptions struct {
	Subreddit string
	Type      UserContentType // posts (default) or comments
	Interval  time.Duration
	Limit     int // page size per poll (default 25)
}

// WatchHandlers holds the callbacks for processing the live feed.
// Only one of the two is called depending on Type.
type WatchHandlers struct {
	OnPost    func(Post)
	OnComment func(Comment)
}

// Watch periodically polls the subreddit and emits the new items
// (posts or comments) via the handlers. Blocks until the ctx is canceled.
func (c *Client) Watch(ctx context.Context, opts WatchOptions, h WatchHandlers) error {
	if opts.Subreddit == "" {
		return fmt.Errorf("subreddit required")
	}
	if opts.Type == "" {
		opts.Type = UserPosts
	}
	interval := opts.Interval
	if interval < minInterval {
		if interval == 0 {
			interval = defaultInterval
		} else {
			interval = minInterval // anti-spam clamp for the API
		}
	}
	limit := clampLimit(opts.Limit)

	seen := make(map[string]struct{})
	first := true

	poll := func() error {
		items, ids, err := c.pollOnce(ctx, opts, limit)
		if err != nil {
			return err
		}
		// Iterate from oldest to newest for a chronological display.
		for i := len(ids) - 1; i >= 0; i-- {
			id := ids[i]
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			// On the first pass, prime the set without re-displaying everything.
			if first {
				continue
			}
			switch v := items[id].(type) {
			case Post:
				if h.OnPost != nil {
					h.OnPost(v)
				}
			case Comment:
				if h.OnComment != nil {
					h.OnComment(v)
				}
			}
		}
		first = false
		return nil
	}

	if err := poll(); err != nil {
		return err
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := poll(); err != nil {
				// Transient error: log and continue rather than killing the feed.
				c.log.Printf("watch: poll error: %v", err)
			}
		}
	}
}

// pollOnce fetches a page and returns the items indexed by fullname,
// plus the order of the ids (from newest to oldest, API order).
func (c *Client) pollOnce(ctx context.Context, opts WatchOptions, limit int) (map[string]any, []string, error) {
	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	q.Set("raw_json", "1")

	items := make(map[string]any)
	var order []string

	if opts.Type == UserComments {
		path := fmt.Sprintf("/r/%s/comments", url.PathEscape(opts.Subreddit))
		var raw thing
		if err := c.getJSON(ctx, path, q, &raw); err != nil {
			return nil, nil, err
		}
		comments, err := parseFlatComments(raw)
		if err != nil {
			return nil, nil, err
		}
		for _, cm := range comments {
			key := KindComment + "_" + cm.ID
			items[key] = cm
			order = append(order, key)
		}
		return items, order, nil
	}

	posts, err := c.Sub(ctx, SubOptions{Subreddit: opts.Subreddit, Sort: SortNew, Limit: limit})
	if err != nil {
		return nil, nil, err
	}
	for _, p := range posts {
		key := p.Fullname
		if key == "" {
			key = KindPost + "_" + p.ID
		}
		items[key] = p
		order = append(order, key)
	}
	return items, order, nil
}
