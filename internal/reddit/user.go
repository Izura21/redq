package reddit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// UserContentType distinguishes a user's posts from comments.
type UserContentType string

const (
	UserPosts    UserContentType = "posts"
	UserComments UserContentType = "comments"
)

// UserOptions parameterizes UserContent.
type UserOptions struct {
	Username string
	Type     UserContentType
	Limit    int
}

// UserContent holds the result (posts OR comments depending on Type).
type UserContent struct {
	Username string    `json:"username"`
	Type     string    `json:"type"`
	Posts    []Post    `json:"posts,omitempty"`
	Comments []Comment `json:"comments,omitempty"`
}

// UserContent fetches a user's posts or comments.
func (c *Client) UserContent(ctx context.Context, opts UserOptions) (*UserContent, error) {
	if opts.Username == "" {
		return nil, fmt.Errorf("username required")
	}
	if opts.Type == "" {
		opts.Type = UserPosts
	}
	limit := clampLimit(opts.Limit)

	var segment string
	switch opts.Type {
	case UserPosts:
		segment = "submitted"
	case UserComments:
		segment = "comments"
	default:
		return nil, fmt.Errorf("invalid content type: %q", opts.Type)
	}

	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	q.Set("raw_json", "1")

	path := fmt.Sprintf("/user/%s/%s", url.PathEscape(opts.Username), segment)

	var raw thing
	if err := c.getJSON(ctx, path, q, &raw); err != nil {
		return nil, fmt.Errorf("content u/%s (%s): %w", opts.Username, opts.Type, err)
	}

	res := &UserContent{Username: opts.Username, Type: string(opts.Type)}
	if opts.Type == UserPosts {
		posts, err := parsePostListing(raw)
		if err != nil {
			return nil, fmt.Errorf("parsing posts u/%s: %w", opts.Username, err)
		}
		res.Posts = posts
	} else {
		comments, err := parseFlatComments(raw)
		if err != nil {
			return nil, fmt.Errorf("parsing comments u/%s: %w", opts.Username, err)
		}
		res.Comments = comments
	}
	return res, nil
}

// parseFlatComments extracts a flat list of comments (t1) from a Listing.
func parseFlatComments(raw thing) ([]Comment, error) {
	if raw.Kind != KindListing {
		return nil, fmt.Errorf("unexpected type %q (expected Listing)", raw.Kind)
	}
	var l listing
	if err := json.Unmarshal(raw.Data, &l); err != nil {
		return nil, fmt.Errorf("decoding listing: %w", err)
	}
	out := make([]Comment, 0, len(l.Children))
	for _, ch := range l.Children {
		if ch.Kind != KindComment {
			continue
		}
		var cd commentData
		if err := json.Unmarshal(ch.Data, &cd); err != nil {
			return nil, fmt.Errorf("decoding comment: %w", err)
		}
		out = append(out, Comment{
			ID:      cd.ID,
			Author:  cd.Author,
			Body:    cd.Body,
			Score:   cd.Score,
			Created: unixToTime(cd.CreatedUTC),
		})
	}
	return out, nil
}
