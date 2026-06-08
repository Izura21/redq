package render

import (
	"encoding/json"
	"io"

	"github.com/Izura21/redq/internal/reddit"
)

// jsonRenderer serializes the results as indented, pipeable JSON.
type jsonRenderer struct{}

func encode(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func (jsonRenderer) Posts(w io.Writer, posts []reddit.Post) error {
	if posts == nil {
		posts = []reddit.Post{}
	}
	return encode(w, posts)
}

func (jsonRenderer) PostDetail(w io.Writer, d *reddit.PostDetail) error { return encode(w, d) }

func (jsonRenderer) Subreddit(w io.Writer, s *reddit.Subreddit) error { return encode(w, s) }

func (jsonRenderer) User(w io.Writer, u *reddit.UserContent) error { return encode(w, u) }

func (jsonRenderer) StreamPost(w io.Writer, p reddit.Post) error { return encode(w, p) }

func (jsonRenderer) StreamComment(w io.Writer, c reddit.Comment) error { return encode(w, c) }
