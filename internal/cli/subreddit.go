package cli

import (
	"os"

	"github.com/spf13/cobra"
)

func newSubredditCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "subreddit <name>",
		Short:   "Show a subreddit's info",
		Args:    cobra.ExactArgs(1),
		Example: "  redq subreddit golang\n  redq subreddit rust -o md",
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

			info, err := client.SubredditInfo(ctx, args[0])
			if err != nil {
				return err
			}
			return r.Subreddit(os.Stdout, info)
		},
	}
}
