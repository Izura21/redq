package render

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Izura21/redq/internal/reddit"
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
)

// tableRenderer produces readable tabular output (optional color).
type tableRenderer struct {
	noColor bool
}

func (r *tableRenderer) bold(s string) string {
	if r.noColor {
		return s
	}
	return color.New(color.Bold).Sprint(s)
}

func (r *tableRenderer) dim(s string) string {
	if r.noColor {
		return s
	}
	return color.New(color.Faint).Sprint(s)
}

func (r *tableRenderer) accent(s string) string {
	if r.noColor {
		return s
	}
	return color.New(color.FgCyan).Sprint(s)
}

func newTable(w io.Writer) *tablewriter.Table {
	t := tablewriter.NewWriter(w)
	t.SetAutoWrapText(false)
	t.SetAutoFormatHeaders(true)
	t.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	t.SetAlignment(tablewriter.ALIGN_LEFT)
	t.SetCenterSeparator("")
	t.SetColumnSeparator("")
	t.SetRowSeparator("")
	t.SetHeaderLine(false)
	t.SetBorder(false)
	t.SetTablePadding("  ")
	t.SetNoWhiteSpace(true)
	return t
}

func (r *tableRenderer) Posts(w io.Writer, posts []reddit.Post) error {
	if len(posts) == 0 {
		fmt.Fprintln(w, r.dim("No results."))
		return nil
	}
	t := newTable(w)
	t.SetHeader([]string{"#", "Score", "Cmts", "Subreddit", "Author", "Title"})
	for i, p := range posts {
		t.Append([]string{
			strconv.Itoa(i + 1),
			strconv.Itoa(p.Score),
			strconv.Itoa(p.NumComments),
			"r/" + p.Subreddit,
			"u/" + p.Author,
			truncate(p.Title, 70),
		})
	}
	t.Render()
	return nil
}

func (r *tableRenderer) PostDetail(w io.Writer, d *reddit.PostDetail) error {
	if d == nil {
		return fmt.Errorf("empty post")
	}
	p := d.Post
	fmt.Fprintln(w, r.bold(p.Title))
	meta := fmt.Sprintf("r/%s · u/%s · %d points · %d comments · %s",
		p.Subreddit, p.Author, p.Score, p.NumComments, p.Created.Format("2006-01-02 15:04"))
	fmt.Fprintln(w, r.dim(meta))
	if p.URL != "" && !p.IsSelf {
		fmt.Fprintln(w, r.accent(p.URL))
	}
	if body := strings.TrimSpace(p.SelfText); body != "" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, body)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, r.bold(fmt.Sprintf("Comments (%d shown):", countComments(d.Comments))))
	if len(d.Comments) == 0 {
		fmt.Fprintln(w, r.dim("  (none)"))
		return nil
	}
	for _, c := range d.Comments {
		r.printComment(w, c)
	}
	return nil
}

func (r *tableRenderer) printComment(w io.Writer, c reddit.Comment) {
	indent := strings.Repeat("  ", c.Depth+1)
	header := fmt.Sprintf("%su/%s (%d):", indent, c.Author, c.Score)
	fmt.Fprintln(w, r.dim(header))
	for _, line := range strings.Split(strings.TrimRight(c.Body, "\n"), "\n") {
		fmt.Fprintf(w, "%s%s\n", indent, line)
	}
	if c.MoreLeft > 0 {
		fmt.Fprintln(w, r.dim(fmt.Sprintf("%s… %d more repl(y/ies) not loaded", indent, c.MoreLeft)))
	}
	for _, child := range c.Replies {
		r.printComment(w, child)
	}
}

func (r *tableRenderer) Subreddit(w io.Writer, s *reddit.Subreddit) error {
	if s == nil {
		return fmt.Errorf("empty subreddit")
	}
	fmt.Fprintln(w, r.bold("r/"+s.Name))
	if s.Title != "" {
		fmt.Fprintln(w, s.Title)
	}
	fmt.Fprintln(w)
	t := newTable(w)
	t.Append([]string{r.dim("Subscribers"), strconv.Itoa(s.Subscribers)})
	t.Append([]string{r.dim("Active"), strconv.Itoa(s.ActiveUsers)})
	t.Append([]string{r.dim("NSFW"), boolFR(s.Over18)})
	if !s.Created.IsZero() {
		t.Append([]string{r.dim("Created"), s.Created.Format("2006-01-02")})
	}
	t.Render()
	if desc := strings.TrimSpace(s.PublicDesc); desc != "" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, desc)
	}
	return nil
}

func (r *tableRenderer) User(w io.Writer, u *reddit.UserContent) error {
	if u == nil {
		return fmt.Errorf("empty user")
	}
	fmt.Fprintln(w, r.bold("u/"+u.Username)+r.dim(" - "+u.Type))
	fmt.Fprintln(w)
	if u.Type == string(reddit.UserComments) {
		if len(u.Comments) == 0 {
			fmt.Fprintln(w, r.dim("No comments."))
			return nil
		}
		t := newTable(w)
		t.SetHeader([]string{"#", "Score", "Date", "Comment"})
		for i, c := range u.Comments {
			t.Append([]string{
				strconv.Itoa(i + 1),
				strconv.Itoa(c.Score),
				c.Created.Format("2006-01-02"),
				truncate(c.Body, 70),
			})
		}
		t.Render()
		return nil
	}
	return r.Posts(w, u.Posts)
}

func (r *tableRenderer) StreamPost(w io.Writer, p reddit.Post) error {
	ts := r.dim(p.Created.Format("15:04:05"))
	fmt.Fprintf(w, "%s  %s  %s\n", ts, r.accent("r/"+p.Subreddit), r.bold(truncate(p.Title, 80)))
	fmt.Fprintf(w, "          %s\n", r.dim(fmt.Sprintf("u/%s · %d pts · %d cmts", p.Author, p.Score, p.NumComments)))
	return nil
}

func (r *tableRenderer) StreamComment(w io.Writer, c reddit.Comment) error {
	ts := r.dim(c.Created.Format("15:04:05"))
	fmt.Fprintf(w, "%s  %s  %s\n", ts, r.accent("u/"+c.Author), truncate(c.Body, 90))
	return nil
}

func boolFR(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func countComments(cs []reddit.Comment) int {
	n := 0
	for _, c := range cs {
		n += 1 + countComments(c.Replies)
	}
	return n
}
