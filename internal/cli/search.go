package cli

import (
	"os"
	"strings"

	"github.com/Izura21/redq/internal/reddit"
	"github.com/spf13/cobra"
)

var (
	searchSubreddit string
	searchSort      string
	searchTime      string
)

func newSearchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search posts",
		Args:  cobra.MinimumNArgs(1),
		Example: "  redq search \"go generics\" -r golang -o json\n" +
			"  redq search \"rust async\" --sort new --time month",
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.Join(args, " ")
			sort, err := parseSearchSort(searchSort)
			if err != nil {
				return err
			}
			tr, err := parseTime(searchTime)
			if err != nil {
				return err
			}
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

			posts, err := client.Search(ctx, reddit.SearchOptions{
				Query:     query,
				Subreddit: searchSubreddit,
				Sort:      sort,
				Time:      tr,
				Limit:     gf.limit,
			})
			if err != nil {
				return err
			}
			return r.Posts(os.Stdout, posts)
		},
	}
	cmd.Flags().StringVarP(&searchSubreddit, "subreddit", "r", "", "restrict to a subreddit")
	cmd.Flags().StringVar(&searchSort, "sort", "relevance", "sort: relevance, hot, top, new, comments")
	cmd.Flags().StringVar(&searchTime, "time", "", "time window: hour, day, week, month, year, all")
	return cmd
}
