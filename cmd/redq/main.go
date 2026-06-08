// Command redq is a read-only CLI for Reddit.
package main

import "github.com/Izura21/redq/internal/cli"

// Variables injected at build time via -ldflags "-X main.version=...".
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cli.Execute(cli.BuildInfo{Version: version, Commit: commit, Date: date})
}
