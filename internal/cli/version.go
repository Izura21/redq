package cli

import (
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/cobra"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version, commit and build date",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(os.Stdout, "redq %s\n", build.Version)
			fmt.Fprintf(os.Stdout, "  commit: %s\n", build.Commit)
			fmt.Fprintf(os.Stdout, "  build:  %s\n", build.Date)
			fmt.Fprintf(os.Stdout, "  go:     %s (%s/%s)\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
			return nil
		},
	}
}
