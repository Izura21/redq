package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/Izura21/redq/internal/reddit"
)

// mdRenderer produces Markdown. Reddit content (untrusted) is treated as
// data: delimited in blockquotes (>), never interpreted as a command.
type mdRenderer struct{}

func (mdRenderer) Posts(w io.Writer, posts []reddit.Post) error {
	if len(posts) == 0 {
		fmt.Fprintln(w, "_No results._")
		return nil
	}
	fmt.Fprintln(w, "| # | Score | Cmts | Subreddit | Author | Title |")
	fmt.Fprintln(w, "|---|------:|-----:|-----------|--------|-------|")
	for i, p := range posts {
		fmt.Fprintf(w, "| %d | %d | %d | r/%s | u/%s | %s |\n",
			i+1, p.Score, p.NumComments, p.Subreddit, mdCell(p.Author), mdCell(p.Title))
	}
	return nil
}

func (mdRenderer) PostDetail(w io.Writer, d *reddit.PostDetail) error {
	if d == nil {
		return fmt.Errorf("empty post")
	}
	p := d.Post
	fmt.Fprintf(w, "# %s\n\n", mdEscape(p.Title))
	fmt.Fprintf(w, "> r/%s · u/%s · %d points · %d comments · %s\n\n",
		p.Subreddit, p.Author, p.Score, p.NumComments, p.Created.Format("2006-01-02 15:04"))
	if p.URL != "" && !p.IsSelf {
		fmt.Fprintf(w, "<%s>\n\n", p.URL)
	}
	if body := strings.TrimSpace(p.SelfText); body != "" {
		fmt.Fprintln(w, blockquote(body))
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "## Comments (%d)\n\n", countComments(d.Comments))
	for _, c := range d.Comments {
		mdComment(w, c)
	}
	return nil
}

func mdComment(w io.Writer, c reddit.Comment) {
	indent := strings.Repeat("  ", c.Depth)
	fmt.Fprintf(w, "%s- **u/%s** (%d):\n", indent, c.Author, c.Score)
	for _, line := range strings.Split(strings.TrimRight(c.Body, "\n"), "\n") {
		fmt.Fprintf(w, "%s  > %s\n", indent, line)
	}
	if c.MoreLeft > 0 {
		fmt.Fprintf(w, "%s  > _… %d more repl(y/ies) not loaded_\n", indent, c.MoreLeft)
	}
	for _, child := range c.Replies {
		mdComment(w, child)
	}
}

func (mdRenderer) Subreddit(w io.Writer, s *reddit.Subreddit) error {
	if s == nil {
		return fmt.Errorf("empty subreddit")
	}
	fmt.Fprintf(w, "# r/%s\n\n", s.Name)
	if s.Title != "" {
		fmt.Fprintf(w, "%s\n\n", mdEscape(s.Title))
	}
	fmt.Fprintf(w, "- **Subscribers**: %d\n", s.Subscribers)
	fmt.Fprintf(w, "- **Active**: %d\n", s.ActiveUsers)
	fmt.Fprintf(w, "- **NSFW**: %s\n", boolFR(s.Over18))
	if !s.Created.IsZero() {
		fmt.Fprintf(w, "- **Created**: %s\n", s.Created.Format("2006-01-02"))
	}
	if desc := strings.TrimSpace(s.PublicDesc); desc != "" {
		fmt.Fprintf(w, "\n%s\n", blockquote(desc))
	}
	return nil
}

func (m mdRenderer) User(w io.Writer, u *reddit.UserContent) error {
	if u == nil {
		return fmt.Errorf("empty user")
	}
	fmt.Fprintf(w, "# u/%s (%s)\n\n", u.Username, u.Type)
	if u.Type == string(reddit.UserComments) {
		if len(u.Comments) == 0 {
			fmt.Fprintln(w, "_No comments._")
			return nil
		}
		for _, c := range u.Comments {
			fmt.Fprintf(w, "- (%d) %s\n", c.Score, mdCell(c.Body))
		}
		return nil
	}
	return m.Posts(w, u.Posts)
}

func (mdRenderer) StreamPost(w io.Writer, p reddit.Post) error {
	fmt.Fprintf(w, "- `%s` r/%s **%s** (u/%s, %d pts)\n",
		p.Created.Format("15:04:05"), p.Subreddit, mdCell(p.Title), p.Author, p.Score)
	return nil
}

func (mdRenderer) StreamComment(w io.Writer, c reddit.Comment) error {
	fmt.Fprintf(w, "- `%s` u/%s: %s\n", c.Created.Format("15:04:05"), c.Author, mdCell(c.Body))
	return nil
}

// mdEscape neutralizes structural Markdown characters in a string.
func mdEscape(s string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_",
		"[", "\\[", "]", "\\]", "#", "\\#",
	)
	return replacer.Replace(s)
}

// mdCell flattens and escapes a value for a Markdown table cell. The Markdown
// escaping happens before the pipe escaping so we don't re-escape the
// backslash introduced by "|" -> "\|".
func mdCell(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = mdEscape(s)
	s = strings.ReplaceAll(s, "|", "\\|")
	return strings.TrimSpace(s)
}

// blockquote prefixes each line with "> " to delimit external content.
func blockquote(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		lines[i] = "> " + l
	}
	return strings.Join(lines, "\n")
}
