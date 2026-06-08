package reddit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// /comments response: [Listing(post), Listing(nested comments + more)].
const samplePostWithComments = `[
  {"kind":"Listing","data":{"children":[
    {"kind":"t3","data":{"id":"p1","name":"t3_p1","title":"Topic","author":"op","subreddit":"golang","score":100,"num_comments":3,"created_utc":1700000000,"is_self":true,"selftext":"post text"}}
  ]}},
  {"kind":"Listing","data":{"children":[
    {"kind":"t1","data":{"id":"c1","author":"alice","body":"top level","score":5,"created_utc":1700000001,"replies":{
      "kind":"Listing","data":{"children":[
        {"kind":"t1","data":{"id":"c1a","author":"bob","body":"level 2 reply","score":2,"created_utc":1700000002,"replies":""}}
      ]}
    }}},
    {"kind":"t1","data":{"id":"c2","author":"carol","body":"another top level","score":1,"created_utc":1700000003,"replies":""}},
    {"kind":"more","data":{"count":12,"children":["x","y"]}}
  ]}}
]`

func TestPostWithComments(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(samplePostWithComments))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	d, err := c.PostWithComments(context.Background(), PostOptions{IDOrURL: "p1", Comments: 10, Depth: 5})
	if err != nil {
		t.Fatalf("PostWithComments: %v", err)
	}
	if d.Post.Title != "Topic" || d.Post.SelfText != "post text" {
		t.Errorf("post parsed incorrectly: %+v", d.Post)
	}
	if len(d.Comments) != 2 {
		t.Fatalf("top-level comments = %d, expected 2", len(d.Comments))
	}
	// First comment has a nested reply.
	if len(d.Comments[0].Replies) != 1 {
		t.Fatalf("replies of c1 = %d, expected 1", len(d.Comments[0].Replies))
	}
	if d.Comments[0].Replies[0].Depth != 1 {
		t.Errorf("reply depth = %d, expected 1", d.Comments[0].Replies[0].Depth)
	}
	// The "more" node must be counted on the last comment of the level.
	if d.Comments[1].MoreLeft != 12 {
		t.Errorf("MoreLeft = %d, expected 12", d.Comments[1].MoreLeft)
	}
}

func TestDepthClamp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(samplePostWithComments))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	// Depth 1: we must not descend into the replies (depth>=maxD cuts off).
	d, err := c.PostWithComments(context.Background(), PostOptions{IDOrURL: "p1", Depth: 1})
	if err != nil {
		t.Fatalf("PostWithComments: %v", err)
	}
	if len(d.Comments) != 2 {
		t.Fatalf("top-level = %d, expected 2", len(d.Comments))
	}
	if len(d.Comments[0].Replies) != 0 {
		t.Errorf("with depth=1, no nested reply expected, got %d", len(d.Comments[0].Replies))
	}
}

func TestExtractPostID(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"1abcde", "1abcde", false},
		{"t3_1abcde", "1abcde", false},
		{"https://www.reddit.com/r/golang/comments/1abcde/some_title/", "1abcde", false},
		{"https://redd.it/1abcde", "1abcde", false},
		{"", "", true},
		{"!!bad!!", "", true},
	}
	for _, tc := range cases {
		got, err := extractPostID(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("extractPostID(%q): expected an error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("extractPostID(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("extractPostID(%q) = %q, expected %q", tc.in, got, tc.want)
		}
	}
}
