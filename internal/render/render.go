// Package render formats the results from the reddit package into different
// output formats (table, json, md) behind a Renderer interface.
package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/Izura21/redq/internal/reddit"
)

// Format enumerates the supported outputs.
type Format string

const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
	FormatMD    Format = "md"
)

// Renderer formats each kind of result to an io.Writer.
type Renderer interface {
	Posts(w io.Writer, posts []reddit.Post) error
	PostDetail(w io.Writer, d *reddit.PostDetail) error
	Subreddit(w io.Writer, s *reddit.Subreddit) error
	User(w io.Writer, u *reddit.UserContent) error
	// Live feed (watch): one item at a time.
	StreamPost(w io.Writer, p reddit.Post) error
	StreamComment(w io.Writer, c reddit.Comment) error
}

// New returns the Renderer matching the format. noColor disables color
// (table). An unknown format returns an error.
func New(format Format, noColor bool) (Renderer, error) {
	switch format {
	case FormatTable, "":
		return &tableRenderer{noColor: noColor}, nil
	case FormatJSON:
		return &jsonRenderer{}, nil
	case FormatMD:
		return &mdRenderer{}, nil
	default:
		return nil, fmt.Errorf("unknown output format: %q (expected table, json or md)", format)
	}
}

// ParseFormat validates a format string.
func ParseFormat(s string) (Format, error) {
	switch Format(strings.ToLower(strings.TrimSpace(s))) {
	case FormatTable:
		return FormatTable, nil
	case FormatJSON:
		return FormatJSON, nil
	case FormatMD:
		return FormatMD, nil
	default:
		return "", fmt.Errorf("invalid format: %q (table, json, md)", s)
	}
}

// truncate shortens a string onto a single line for table display.
func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.TrimSpace(s)
	if max <= 1 || len([]rune(s)) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max-1]) + "…"
}
