package cli

import (
	"os"

	"github.com/Izura21/redq/internal/reddit"
	"github.com/spf13/cobra"
)

var (
	postComments int
	postDepth    int
)

func newPostCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "post <id|url>",
		Short: "Show a post and its comment tree",
		Args:  cobra.ExactArgs(1),
		Example: "  redq post 1abcde --comments 10 --depth 2\n" +
			"  redq post https://www.reddit.com/r/golang/comments/1abcde/...",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient()
			if err != nil {
				return err
			}
			r, err := newRenderer()
			if err != nil {
				return err
			}
			ctx, cancel := cmdContext(true)
			defer cancel()

			detail, err := client.PostWithComments(ctx, reddit.PostOptions{
				IDOrURL:  args[0],
				Comments: postComments,
				Depth:    postDepth,
			})
			if err != nil {
				return err
			}
			return r.PostDetail(os.Stdout, detail)
		},
	}
	cmd.Flags().IntVar(&postComments, "comments", 20, "number of top-level comments (clamped to 100)")
	cmd.Flags().IntVar(&postDepth, "depth", 3, "max tree depth (clamped to 10)")
	return cmd
}
