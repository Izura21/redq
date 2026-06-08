// Package reddit provides a read-only client for the Reddit API.
// No dependency on cobra: this package is the reusable, testable core.
package reddit

import (
	"encoding/json"
	"time"
)

// Reddit "fullname" prefixes.
const (
	KindComment   = "t1"
	KindAccount   = "t2"
	KindPost      = "t3"
	KindMessage   = "t4"
	KindSubreddit = "t5"
	KindMore      = "more"
	KindListing   = "Listing"
)

// Post represents a Reddit submission (t3) in normalized form.
type Post struct {
	ID          string    `json:"id"`
	Fullname    string    `json:"fullname"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	Subreddit   string    `json:"subreddit"`
	Score       int       `json:"score"`
	UpvoteRatio float64   `json:"upvote_ratio"`
	NumComments int       `json:"num_comments"`
	Created     time.Time `json:"created"`
	URL         string    `json:"url"`
	Permalink   string    `json:"permalink"`
	SelfText    string    `json:"selftext"`
	IsSelf      bool      `json:"is_self"`
	Over18      bool      `json:"over_18"`
	Stickied    bool      `json:"stickied"`
	Flair       string    `json:"flair,omitempty"`
}

// Comment represents a comment (t1) with its nested replies.
type Comment struct {
	ID       string    `json:"id"`
	Author   string    `json:"author"`
	Body     string    `json:"body"`
	Score    int       `json:"score"`
	Created  time.Time `json:"created"`
	Depth    int       `json:"depth"`
	Replies  []Comment `json:"replies,omitempty"`
	MoreLeft int       `json:"more_count,omitempty"` // unloaded comments ("more" node)
}

// PostDetail = a post and its comment tree.
type PostDetail struct {
	Post     Post      `json:"post"`
	Comments []Comment `json:"comments"`
}

// Subreddit represents the metadata of a subreddit (t5).
type Subreddit struct {
	Name        string    `json:"name"`
	Title       string    `json:"title"`
	Subscribers int       `json:"subscribers"`
	ActiveUsers int       `json:"active_users"`
	Description string    `json:"description"`
	PublicDesc  string    `json:"public_description"`
	Created     time.Time `json:"created"`
	Over18      bool      `json:"over_18"`
	URL         string    `json:"url"`
}

// --- Raw Reddit API structures (deserialization) ---

// thing is the generic envelope { "kind": "...", "data": {...} }.
type thing struct {
	Kind string          `json:"kind"`
	Data json.RawMessage `json:"data"`
}

// listing is the payload of a Listing: { "children": [thing...], "after": "..." }.
type listing struct {
	Children []thing `json:"children"`
	After    string  `json:"after"`
	Before   string  `json:"before"`
}

// postData maps the useful fields of a t3.
type postData struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Title         string  `json:"title"`
	Author        string  `json:"author"`
	Subreddit     string  `json:"subreddit"`
	Score         int     `json:"score"`
	UpvoteRatio   float64 `json:"upvote_ratio"`
	NumComments   int     `json:"num_comments"`
	CreatedUTC    float64 `json:"created_utc"`
	URL           string  `json:"url"`
	Permalink     string  `json:"permalink"`
	SelfText      string  `json:"selftext"`
	IsSelf        bool    `json:"is_self"`
	Over18        bool    `json:"over_18"`
	Stickied      bool    `json:"stickied"`
	LinkFlairText string  `json:"link_flair_text"`
}

// commentData maps the useful fields of a t1. Replies is polymorphic
// (Listing or empty string), hence json.RawMessage decoded by hand.
type commentData struct {
	ID         string          `json:"id"`
	Author     string          `json:"author"`
	Body       string          `json:"body"`
	Score      int             `json:"score"`
	CreatedUTC float64         `json:"created_utc"`
	Depth      int             `json:"depth"`
	Replies    json.RawMessage `json:"replies"`
}

// moreData maps a "more" node (unloaded comments).
type moreData struct {
	Count    int      `json:"count"`
	Children []string `json:"children"`
}

// subredditData maps the useful fields of a t5.
type subredditData struct {
	DisplayName       string  `json:"display_name"`
	Title             string  `json:"title"`
	Subscribers       int     `json:"subscribers"`
	ActiveUserCount   int     `json:"active_user_count"`
	Description       string  `json:"description"`
	PublicDescription string  `json:"public_description"`
	CreatedUTC        float64 `json:"created_utc"`
	Over18            bool    `json:"over18"`
	URL               string  `json:"url"`
}

// toPost converts a raw postData into a normalized Post.
func (d postData) toPost() Post {
	return Post{
		ID:          d.ID,
		Fullname:    d.Name,
		Title:       d.Title,
		Author:      d.Author,
		Subreddit:   d.Subreddit,
		Score:       d.Score,
		UpvoteRatio: d.UpvoteRatio,
		NumComments: d.NumComments,
		Created:     unixToTime(d.CreatedUTC),
		URL:         d.URL,
		Permalink:   d.Permalink,
		SelfText:    d.SelfText,
		IsSelf:      d.IsSelf,
		Over18:      d.Over18,
		Stickied:    d.Stickied,
		Flair:       d.LinkFlairText,
	}
}

func (d subredditData) toSubreddit() Subreddit {
	return Subreddit{
		Name:        d.DisplayName,
		Title:       d.Title,
		Subscribers: d.Subscribers,
		ActiveUsers: d.ActiveUserCount,
		Description: d.Description,
		PublicDesc:  d.PublicDescription,
		Created:     unixToTime(d.CreatedUTC),
		Over18:      d.Over18,
		URL:         d.URL,
	}
}

func unixToTime(sec float64) time.Time {
	if sec <= 0 {
		return time.Time{}
	}
	return time.Unix(int64(sec), 0).UTC()
}
