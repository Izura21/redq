package reddit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSubredditInfo(t *testing.T) {
	const body = `{"kind":"t5","data":{
		"display_name":"golang","title":"The Go Programming Language",
		"subscribers":300000,"active_user_count":1200,
		"public_description":"Gophers","over18":false,"created_utc":1200000000}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	s, err := c.SubredditInfo(context.Background(), "golang")
	if err != nil {
		t.Fatalf("SubredditInfo: %v", err)
	}
	if s.Name != "golang" || s.Subscribers != 300000 || s.ActiveUsers != 1200 {
		t.Errorf("subreddit parsed incorrectly: %+v", s)
	}
}

func TestUserPosts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(sampleListing))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	u, err := c.UserContent(context.Background(), UserOptions{Username: "alice", Type: UserPosts})
	if err != nil {
		t.Fatalf("UserContent: %v", err)
	}
	if u.Type != "posts" || len(u.Posts) != 2 {
		t.Errorf("user posts parsed incorrectly: type=%s n=%d", u.Type, len(u.Posts))
	}
}

func TestUserComments(t *testing.T) {
	const body = `{"kind":"Listing","data":{"children":[
		{"kind":"t1","data":{"id":"c1","author":"alice","body":"a comment","score":3,"created_utc":1700000000}}
	]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	u, err := c.UserContent(context.Background(), UserOptions{Username: "alice", Type: UserComments})
	if err != nil {
		t.Fatalf("UserContent: %v", err)
	}
	if u.Type != "comments" || len(u.Comments) != 1 || u.Comments[0].Body != "a comment" {
		t.Errorf("user comments parsed incorrectly: %+v", u)
	}
}
