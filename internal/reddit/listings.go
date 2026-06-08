package reddit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// Sort enumerates the possible sorts of a subreddit listing.
type Sort string

const (
	SortHot    Sort = "hot"
	SortNew    Sort = "new"
	SortTop    Sort = "top"
	SortRising Sort = "rising"
)

// TimeRange is a time filter (relevant for top).
type TimeRange string

const (
	TimeHour  TimeRange = "hour"
	TimeDay   TimeRange = "day"
	TimeWeek  TimeRange = "week"
	TimeMonth TimeRange = "month"
	TimeYear  TimeRange = "year"
	TimeAll   TimeRange = "all"
)

// SubOptions parameterizes Sub.
type SubOptions struct {
	Subreddit string
	Sort      Sort
	Time      TimeRange
	Limit     int
}

// Sub fetches a subreddit's posts according to the requested sort.
func (c *Client) Sub(ctx context.Context, opts SubOptions) ([]Post, error) {
	if opts.Subreddit == "" {
		return nil, fmt.Errorf("subreddit required")
	}
	if opts.Sort == "" {
		opts.Sort = SortHot
	}
	limit := clampLimit(opts.Limit)

	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	q.Set("raw_json", "1")
	if opts.Sort == SortTop && opts.Time != "" {
		q.Set("t", string(opts.Time))
	}

	path := fmt.Sprintf("/r/%s/%s", url.PathEscape(opts.Subreddit), opts.Sort)

	var raw thing
	if err := c.getJSON(ctx, path, q, &raw); err != nil {
		return nil, fmt.Errorf("listing r/%s (%s): %w", opts.Subreddit, opts.Sort, err)
	}
	posts, err := parsePostListing(raw)
	if err != nil {
		return nil, fmt.Errorf("parsing listing r/%s: %w", opts.Subreddit, err)
	}
	return posts, nil
}

// parsePostListing extracts the posts (t3) from a Listing envelope.
func parsePostListing(raw thing) ([]Post, error) {
	if raw.Kind != KindListing {
		return nil, fmt.Errorf("unexpected type %q (expected Listing)", raw.Kind)
	}
	var l listing
	if err := json.Unmarshal(raw.Data, &l); err != nil {
		return nil, fmt.Errorf("decoding listing: %w", err)
	}
	posts := make([]Post, 0, len(l.Children))
	for _, ch := range l.Children {
		if ch.Kind != KindPost {
			continue
		}
		var pd postData
		if err := json.Unmarshal(ch.Data, &pd); err != nil {
			return nil, fmt.Errorf("decoding post: %w", err)
		}
		posts = append(posts, pd.toPost())
	}
	return posts, nil
}

const maxLimit = 100

// clampLimit constrains the number of results to [1, 100].
func clampLimit(n int) int {
	if n <= 0 {
		return 25
	}
	if n > maxLimit {
		return maxLimit
	}
	return n
}
