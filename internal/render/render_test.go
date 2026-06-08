package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Izura21/redq/internal/reddit"
)

var samplePosts = []reddit.Post{
	{ID: "a", Title: "Hello | World", Author: "alice", Subreddit: "golang", Score: 5, NumComments: 2},
}

func TestJSONRendererPipeable(t *testing.T) {
	r, err := New(FormatJSON, true)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := r.Posts(&buf, samplePosts); err != nil {
		t.Fatal(err)
	}
	var out []reddit.Post
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("JSON output not parseable: %v", err)
	}
	if len(out) != 1 || out[0].Title != "Hello | World" {
		t.Errorf("incorrect JSON round-trip: %+v", out)
	}
}

func TestMarkdownEscapesPipeInTableCell(t *testing.T) {
	r, _ := New(FormatMD, true)
	var buf bytes.Buffer
	if err := r.Posts(&buf, samplePosts); err != nil {
		t.Fatal(err)
	}
	// The pipe in the title must be escaped so it doesn't break the Markdown table.
	if !strings.Contains(buf.String(), `Hello \| World`) {
		t.Errorf("the pipe was not escaped:\n%s", buf.String())
	}
}

func TestMarkdownPostDetailQuotesUntrustedBody(t *testing.T) {
	r, _ := New(FormatMD, true)
	detail := &reddit.PostDetail{
		Post: reddit.Post{Title: "T", SelfText: "# not a heading\nline 2"},
	}
	var buf bytes.Buffer
	if err := r.PostDetail(&buf, detail); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	// The external body must be delimited as a blockquote (>) so it stays data.
	if !strings.Contains(out, "> # not a heading") {
		t.Errorf("the untrusted body is not delimited as a blockquote:\n%s", out)
	}
}

func TestNewRejectsUnknownFormat(t *testing.T) {
	if _, err := New(Format("xml"), false); err == nil {
		t.Error("expected an error for an unknown format")
	}
}

func TestParseFormat(t *testing.T) {
	for _, in := range []string{"table", "JSON", " md "} {
		if _, err := ParseFormat(in); err != nil {
			t.Errorf("ParseFormat(%q) unexpected: %v", in, err)
		}
	}
	if _, err := ParseFormat("yaml"); err == nil {
		t.Error("ParseFormat(yaml) should fail")
	}
}
