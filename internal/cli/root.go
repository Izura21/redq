// Package cli implements redq's command layer (cobra).
// Each command lives in its own file. The CLI never speaks HTTP
// directly: it calls the reddit package then passes the result to render.
package cli

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/Izura21/redq/internal/config"
	"github.com/Izura21/redq/internal/reddit"
	"github.com/Izura21/redq/internal/render"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// BuildInfo holds the version metadata injected at build time.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

// globalFlags holds the state shared across commands (persistent flags).
type globalFlags struct {
	output  string
	asJSON  bool
	limit   int
	noColor bool
	config  string
	timeout time.Duration
	verbose bool
}

var (
	build BuildInfo
	gf    globalFlags
)

// verboseLogger writes to stderr in verbose mode; otherwise discards.
type verboseLogger struct{ enabled bool }

func (l verboseLogger) Printf(format string, args ...any) {
	if l.enabled {
		log.Printf("[redq] "+format, args...)
	}
}

// Execute builds and runs the rootCmd. Exits the process with a non-zero
// exit code on error (clean message, never a raw dump).
func Execute(info BuildInfo) {
	build = info
	root := newRootCmd()
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "redq",
		Short: "redq - read-only CLI for Reddit (subreddits, posts, search, live feed)",
		Long: "redq queries Reddit read-only: a subreddit's posts, comment trees,\n" +
			"search, subreddit info, a user's content, and a live feed.\n" +
			"Runs in anonymous mode by default; app-only OAuth if REDDIT_CLIENT_ID/SECRET are set.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       build.Version,
	}

	pf := root.PersistentFlags()
	pf.StringVarP(&gf.output, "output", "o", "table", "output format: table, json, md")
	pf.BoolVar(&gf.asJSON, "json", false, "shortcut for --output json")
	pf.IntVarP(&gf.limit, "limit", "l", 25, "max number of results (clamped to 100)")
	pf.BoolVar(&gf.noColor, "no-color", false, "disable color")
	pf.StringVar(&gf.config, "config", "", "path to an alternate config file")
	pf.DurationVar(&gf.timeout, "timeout", 30*time.Second, "global HTTP timeout")
	pf.BoolVarP(&gf.verbose, "verbose", "v", false, "verbose logs on stderr (secrets masked)")

	root.AddCommand(
		newSubCmd(),
		newSortAliasCmd(reddit.SortHot),
		newSortAliasCmd(reddit.SortNew),
		newSortAliasCmd(reddit.SortTop),
		newSortAliasCmd(reddit.SortRising),
		newPostCmd(),
		newSearchCmd(),
		newSubredditCmd(),
		newUserCmd(),
		newWatchCmd(),
		newVersionCmd(),
	)
	return root
}

// resolveFormat determines the effective format (--json wins).
func resolveFormat() (render.Format, error) {
	if gf.asJSON {
		return render.FormatJSON, nil
	}
	return render.ParseFormat(gf.output)
}

// newRenderer builds the Renderer according to the flags, handling color.
func newRenderer() (render.Renderer, error) {
	format, err := resolveFormat()
	if err != nil {
		return nil, err
	}
	noColor := gf.noColor || !isTerminal(os.Stdout) || os.Getenv("NO_COLOR") != ""
	color.NoColor = noColor
	return render.New(format, noColor)
}

// newClient builds a reddit client from the config (env + file).
func newClient() (*reddit.Client, error) {
	cfg, err := config.Load(gf.config)
	if err != nil {
		return nil, err
	}
	opts := []reddit.Option{
		reddit.WithTimeout(gf.timeout),
		reddit.WithLogger(verboseLogger{enabled: gf.verbose}),
	}
	if cfg.HasCredentials() {
		opts = append(opts, reddit.WithAuth(cfg.ClientID, cfg.ClientSecret))
	}
	c := reddit.NewClient(build.Version, opts...)
	if gf.verbose {
		if c.Authenticated() {
			fmt.Fprintln(os.Stderr, "[redq] app-only OAuth mode (oauth.reddit.com)")
		} else {
			fmt.Fprintln(os.Stderr, "[redq] anonymous mode (www.reddit.com)")
		}
	}
	return c, nil
}

// cmdContext returns a context cancelled on Ctrl-C, bounded by the global
// timeout (except for long-running commands like watch, which pass 0).
func cmdContext(withTimeout bool) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	if withTimeout && gf.timeout > 0 {
		ctx, cancel := context.WithTimeout(ctx, gf.timeout)
		return ctx, func() { cancel(); stop() }
	}
	return ctx, stop
}

func isTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}
