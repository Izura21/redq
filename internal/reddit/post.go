package reddit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const maxDepth = 10

// PostOptions parameterizes PostWithComments.
type PostOptions struct {
	// IDOrURL accepts a raw ID (e.g. "1abcde"), a fullname (t3_1abcde),
	// or a full Reddit URL.
	IDOrURL  string
	Comments int // number of top-level comments to load (default 20)
	Depth    int // max tree depth (default 3, max 10)
}

var (
	// /comments/<id>/ in a permalink URL.
	reCommentsID = regexp.MustCompile(`/comments/([a-z0-9]+)`)
	// Short URL redd.it/<id>.
	reShortID = regexp.MustCompile(`redd\.it/([a-z0-9]+)`)
	// Standalone valid id.
	reBareID = regexp.MustCompile(`^[a-z0-9]+$`)
)

// PostWithComments fetches a post and its bounded comment tree.
func (c *Client) PostWithComments(ctx context.Context, opts PostOptions) (*PostDetail, error) {
	id, err := extractPostID(opts.IDOrURL)
	if err != nil {
		return nil, err
	}
	comments := opts.Comments
	if comments <= 0 {
		comments = 20
	} else if comments > maxLimit {
		comments = maxLimit
	}
	depth := opts.Depth
	if depth <= 0 {
		depth = 3
	} else if depth > maxDepth {
		depth = maxDepth
	}

	q := url.Values{}
	q.Set("limit", strconv.Itoa(comments))
	q.Set("depth", strconv.Itoa(depth))
	q.Set("raw_json", "1")

	path := fmt.Sprintf("/comments/%s", url.PathEscape(id))

	// The /comments endpoint returns an array [Listing(post), Listing(comments)].
	var raw []thing
	if err := c.getJSON(ctx, path, q, &raw); err != nil {
		return nil, fmt.Errorf("fetch post %s: %w", id, err)
	}
	if len(raw) < 2 {
		return nil, fmt.Errorf("malformed post %s response (%d listings)", id, len(raw))
	}

	posts, err := parsePostListing(raw[0])
	if err != nil {
		return nil, fmt.Errorf("parsing post %s: %w", id, err)
	}
	if len(posts) == 0 {
		return nil, fmt.Errorf("post %s not found", id)
	}

	tree, err := parseCommentListing(raw[1], depth)
	if err != nil {
		return nil, fmt.Errorf("parsing comments %s: %w", id, err)
	}

	return &PostDetail{Post: posts[0], Comments: tree}, nil
}

// extractPostID normalizes an ID/URL/fullname into a raw ID.
func extractPostID(in string) (string, error) {
	s := strings.TrimSpace(in)
	if s == "" {
		return "", fmt.Errorf("post identifier required")
	}
	// Fullname t3_xxx -> xxx
	if strings.HasPrefix(s, KindPost+"_") {
		s = strings.TrimPrefix(s, KindPost+"_")
	}
	// URL containing /comments/<id>
	if m := reCommentsID.FindStringSubmatch(s); m != nil {
		return m[1], nil
	}
	// Short URL redd.it/<id>
	if m := reShortID.FindStringSubmatch(s); m != nil {
		return m[1], nil
	}
	// Raw ID
	if reBareID.MatchString(s) {
		return s, nil
	}
	return "", fmt.Errorf("invalid post identifier: %q (expected an ID, a t3_xxx, or a Reddit URL)", in)
}

// parseCommentListing builds the comment tree recursively,
// stopping at maxD (replicates _format_comment_tree, in Go, with a guard).
func parseCommentListing(raw thing, maxD int) ([]Comment, error) {
	if raw.Kind != KindListing {
		return nil, fmt.Errorf("unexpected type %q (expected Listing)", raw.Kind)
	}
	var l listing
	if err := json.Unmarshal(raw.Data, &l); err != nil {
		return nil, fmt.Errorf("decoding comments listing: %w", err)
	}
	return parseChildren(l.Children, 0, maxD)
}

func parseChildren(children []thing, depth, maxD int) ([]Comment, error) {
	if depth >= maxD {
		return nil, nil
	}
	out := make([]Comment, 0, len(children))
	for _, ch := range children {
		switch ch.Kind {
		case KindComment:
			var cd commentData
			if err := json.Unmarshal(ch.Data, &cd); err != nil {
				return nil, fmt.Errorf("decoding comment: %w", err)
			}
			com := Comment{
				ID:      cd.ID,
				Author:  cd.Author,
				Body:    cd.Body,
				Score:   cd.Score,
				Created: unixToTime(cd.CreatedUTC),
				Depth:   depth,
			}
			// Replies: either "" (empty string) or a nested Listing.
			replies, more, err := parseReplies(cd.Replies, depth+1, maxD)
			if err != nil {
				return nil, err
			}
			com.Replies = replies
			com.MoreLeft = more
			out = append(out, com)
		case KindMore:
			// "more" node: we don't expand it (bounded read), we just count.
			var md moreData
			if err := json.Unmarshal(ch.Data, &md); err == nil && len(out) > 0 {
				// Attach the counter to the last comment of the level.
				out[len(out)-1].MoreLeft += md.Count
			}
		}
	}
	return out, nil
}

// parseReplies decodes the polymorphic Replies field. It returns the replies
// and the number of unloaded "more" comments at this level.
func parseReplies(raw json.RawMessage, depth, maxD int) ([]Comment, int, error) {
	if len(raw) == 0 {
		return nil, 0, nil
	}
	// Empty string "" case: no replies.
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return nil, 0, nil
	}
	var t thing
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, 0, nil // tolerant: unexpected field => no replies
	}
	if t.Kind != KindListing {
		return nil, 0, nil
	}
	var l listing
	if err := json.Unmarshal(t.Data, &l); err != nil {
		return nil, 0, fmt.Errorf("decoding replies: %w", err)
	}
	replies, err := parseChildren(l.Children, depth, maxD)
	return replies, 0, err
}
