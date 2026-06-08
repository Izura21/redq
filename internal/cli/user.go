package cli

import (
	"os"
	"strings"

	"github.com/Izura21/redq/internal/reddit"
	"github.com/spf13/cobra"
)

var userType string

func newUserCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "user <username>",
		Short:   "Show a user's posts or comments",
		Args:    cobra.ExactArgs(1),
		Example: "  redq user spez\n  redq user spez --type comments",
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := parseUserType(userType)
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

			username := strings.TrimPrefix(strings.TrimSpace(args[0]), "u/")
			content, err := client.UserContent(ctx, reddit.UserOptions{
				Username: username,
				Type:     t,
				Limit:    gf.limit,
			})
			if err != nil {
				return err
			}
			return r.User(os.Stdout, content)
		},
	}
	cmd.Flags().StringVar(&userType, "type", "posts", "content: posts, comments")
	return cmd
}
