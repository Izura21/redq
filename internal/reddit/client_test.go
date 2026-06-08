package reddit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// newTestClient creates a client pointing to an httptest server (anonymous mode).
func newTestClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	return NewClient("test", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
}

func TestUserAgentIsSet(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		w.Write([]byte(`{"kind":"Listing","data":{"children":[]}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Sub(context.Background(), SubOptions{Subreddit: "golang"}); err != nil {
		t.Fatalf("Sub: %v", err)
	}
	if !strings.HasPrefix(gotUA, "redq/test") {
		t.Errorf("User-Agent = %q, expected prefix redq/test", gotUA)
	}
	if !strings.Contains(gotUA, "github.com/Izura21/redq") {
		t.Errorf("User-Agent = %q, must contain the project URL", gotUA)
	}
}

func TestAnonymousAddsJSONSuffix(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Write([]byte(`{"kind":"Listing","data":{"children":[]}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Sub(context.Background(), SubOptions{Subreddit: "golang"}); err != nil {
		t.Fatalf("Sub: %v", err)
	}
	if !strings.HasSuffix(gotPath, ".json") {
		t.Errorf("path = %q, expected .json suffix in anonymous mode", gotPath)
	}
}

func TestRetryOn429ThenSuccess(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(`{"kind":"Listing","data":{"children":[]}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := c.Sub(ctx, SubOptions{Subreddit: "golang"}); err != nil {
		t.Fatalf("Sub after retry: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("calls = %d, expected 2 (a 429 then success)", got)
	}
}

func TestNotFoundIsNotRetried(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Sub(context.Background(), SubOptions{Subreddit: "doesnotexist"})
	if err == nil {
		t.Fatal("expected a 404 error")
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("calls = %d, expected 1 (404 not retried)", got)
	}
}

func TestClampLimit(t *testing.T) {
	cases := []struct{ in, want int }{
		{0, 25}, {-5, 25}, {50, 50}, {100, 100}, {200, 100}, {1, 1},
	}
	for _, tc := range cases {
		if got := clampLimit(tc.in); got != tc.want {
			t.Errorf("clampLimit(%d) = %d, expected %d", tc.in, got, tc.want)
		}
	}
}

func TestBackoffBounded(t *testing.T) {
	for i := 1; i <= 6; i++ {
		if d := backoff(i); d > 60*time.Second {
			t.Errorf("backoff(%d) = %s exceeds the 60s cap", i, d)
		}
	}
}
