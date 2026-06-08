package reddit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const sampleListing = `{
  "kind": "Listing",
  "data": {
    "children": [
      {"kind": "t3", "data": {
        "id": "abc1", "name": "t3_abc1", "title": "First post",
        "author": "alice", "subreddit": "golang", "score": 42,
        "num_comments": 7, "created_utc": 1700000000, "is_self": true,
        "selftext": "body", "url": "https://reddit.com/x"
      }},
      {"kind": "t3", "data": {
        "id": "abc2", "name": "t3_abc2", "title": "Second post",
        "author": "bob", "subreddit": "golang", "score": 10,
        "num_comments": 0, "created_utc": 1700000100
      }},
      {"kind": "t5", "data": {"display_name": "ignored"}}
    ],
    "after": "t3_abc2"
  }
}`

func TestSubParsesPosts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(sampleListing))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	posts, err := c.Sub(context.Background(), SubOptions{Subreddit: "golang", Sort: SortHot, Limit: 5})
	if err != nil {
		t.Fatalf("Sub: %v", err)
	}
	if len(posts) != 2 {
		t.Fatalf("len(posts) = %d, expected 2 (the t5 must be ignored)", len(posts))
	}
	p := posts[0]
	if p.ID != "abc1" || p.Title != "First post" || p.Author != "alice" {
		t.Errorf("post[0] parsed incorrectly: %+v", p)
	}
	if p.Score != 42 || p.NumComments != 7 {
		t.Errorf("score/comments parsed incorrectly: %d / %d", p.Score, p.NumComments)
	}
	if p.Created.IsZero() {
		t.Error("created_utc not converted to time.Time")
	}
}

func TestSubRequiresName(t *testing.T) {
	c := NewClient("test")
	if _, err := c.Sub(context.Background(), SubOptions{}); err == nil {
		t.Error("expected an error when the subreddit is empty")
	}
}

func TestSubSortAndTimeInQuery(t *testing.T) {
	var gotSort, gotT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The path ends with /top.json; t must be present.
		gotSort = r.URL.Path
		gotT = r.URL.Query().Get("t")
		w.Write([]byte(`{"kind":"Listing","data":{"children":[]}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Sub(context.Background(), SubOptions{Subreddit: "golang", Sort: SortTop, Time: TimeWeek, Limit: 5})
	if err != nil {
		t.Fatalf("Sub: %v", err)
	}
	if gotT != "week" {
		t.Errorf("query t = %q, expected week", gotT)
	}
	if want := "/r/golang/top.json"; gotSort != want {
		t.Errorf("path = %q, expected %q", gotSort, want)
	}
}
