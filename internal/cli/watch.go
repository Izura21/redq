package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Izura21/redq/internal/reddit"
	"github.com/spf13/cobra"
)

var (
	watchType     string
	watchInterval time.Duration
)

func newWatchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watch <subreddit>",
		Short: "Live feed: shows new posts/comments as they arrive",
		Args:  cobra.ExactArgs(1),
		Example: "  redq watch golang --interval 15s\n" +
			"  redq watch rust --type comments",
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := parseUserType(watchType)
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
			// No global timeout: watch is intentionally long-running.
			ctx, cancel := cmdContext(false)
			defer cancel()

			sub := strings.TrimPrefix(strings.TrimSpace(args[0]), "r/")
			fmt.Fprintf(os.Stderr, "Watching r/%s (%s) every %s - Ctrl-C to stop.\n",
				sub, t, effectiveInterval(watchInterval))

			handlers := reddit.WatchHandlers{
				OnPost:    func(p reddit.Post) { _ = r.StreamPost(os.Stdout, p) },
				OnComment: func(c reddit.Comment) { _ = r.StreamComment(os.Stdout, c) },
			}
			err = client.Watch(ctx, reddit.WatchOptions{
				Subreddit: sub,
				Type:      t,
				Interval:  watchInterval,
				Limit:     gf.limit,
			}, handlers)
			// Cancellation via Ctrl-C is a normal end, not an error.
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				fmt.Fprintln(os.Stderr, "\nStopped.")
				return nil
			}
			return err
		},
	}
	cmd.Flags().StringVar(&watchType, "type", "posts", "feed: posts, comments")
	cmd.Flags().DurationVar(&watchInterval, "interval", 30*time.Second, "poll interval (min 5s)")
	return cmd
}

func effectiveInterval(d time.Duration) time.Duration {
	if d < 5*time.Second {
		if d == 0 {
			return 30 * time.Second
		}
		return 5 * time.Second
	}
	return d
}
