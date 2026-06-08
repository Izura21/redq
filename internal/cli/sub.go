package cli

import (
	"fmt"
	"os"

	"github.com/Izura21/redq/internal/reddit"
	"github.com/spf13/cobra"
)

var (
	subSort string
	subTime string
)

func newSubCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sub <subreddit>",
		Short: "List a subreddit's posts",
		Args:  cobra.ExactArgs(1),
		Example: "  redq sub golang --sort top --time week\n" +
			"  redq sub rust -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			sort, err := parseSort(subSort)
			if err != nil {
				return err
			}
			tr, err := parseTime(subTime)
			if err != nil {
				return err
			}
			return runSub(args[0], sort, tr)
		},
	}
	cmd.Flags().StringVar(&subSort, "sort", "hot", "sort: hot, new, top, rising")
	cmd.Flags().StringVar(&subTime, "time", "", "time window (top): hour, day, week, month, year, all")
	return cmd
}

// newSortAliasCmd generates the hot/new/top/rising aliases = sub --sort=...
func newSortAliasCmd(sort reddit.Sort) *cobra.Command {
	var aliasTime string
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("%s <subreddit>", sort),
		Short: fmt.Sprintf("Alias for `sub --sort=%s`", sort),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tr, err := parseTime(aliasTime)
			if err != nil {
				return err
			}
			return runSub(args[0], sort, tr)
		},
	}
	if sort == reddit.SortTop {
		cmd.Flags().StringVar(&aliasTime, "time", "", "time window: hour, day, week, month, year, all")
	}
	return cmd
}

func runSub(subreddit string, sort reddit.Sort, tr reddit.TimeRange) error {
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

	posts, err := client.Sub(ctx, reddit.SubOptions{
		Subreddit: subreddit,
		Sort:      sort,
		Time:      tr,
		Limit:     gf.limit,
	})
	if err != nil {
		return err
	}
	return r.Posts(os.Stdout, posts)
}
