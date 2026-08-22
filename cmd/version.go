package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the APKFetch version and build information",
	Run: func(cmd *cobra.Command, args []string) {
		if term.IsJSON() {
			term.JSON(map[string]interface{}{
				"version":    Version,
				"commit":     Commit,
				"build_date": BuildDate,
				"os":         runtime.GOOS,
				"arch":       runtime.GOARCH,
				"go_version": runtime.Version(),
			})
			return
		}

		fmt.Printf("apkfetch version %s (%s, %s/%s, go %s)\n", Version, BuildDate, runtime.GOOS, runtime.GOARCH, runtime.Version())
	},
}

