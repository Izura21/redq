package reddit

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// SearchSort enumerates the search sorts.
type SearchSort string

const (
	SearchRelevance SearchSort = "relevance"
	SearchHot       SearchSort = "hot"
	SearchTop       SearchSort = "top"
	SearchNew       SearchSort = "new"
	SearchComments  SearchSort = "comments"
)

// SearchOptions parameterizes Search.
type SearchOptions struct {
	Query     string
	Subreddit string // if non-empty: restricted search (r/<sub>)
	Sort      SearchSort
	Time      TimeRange
	Limit     int
}

// Search searches for posts. If Subreddit is set, the search is
// restricted to that subreddit.
func (c *Client) Search(ctx context.Context, opts SearchOptions) ([]Post, error) {
	if opts.Query == "" {
		return nil, fmt.Errorf("empty search query")
	}
	if opts.Sort == "" {
		opts.Sort = SearchRelevance
	}
	limit := clampLimit(opts.Limit)

	q := url.Values{}
	q.Set("q", opts.Query)
	q.Set("limit", strconv.Itoa(limit))
	q.Set("sort", string(opts.Sort))
	q.Set("raw_json", "1")
	if opts.Time != "" {
		q.Set("t", string(opts.Time))
	}

	var path string
	if opts.Subreddit != "" {
		q.Set("restrict_sr", "1")
		path = fmt.Sprintf("/r/%s/search", url.PathEscape(opts.Subreddit))
	} else {
		path = "/search"
	}

	var raw thing
	if err := c.getJSON(ctx, path, q, &raw); err != nil {
		return nil, fmt.Errorf("search %q: %w", opts.Query, err)
	}
	posts, err := parsePostListing(raw)
	if err != nil {
		return nil, fmt.Errorf("parsing search results: %w", err)
	}
	return posts, nil
}
