package cmd

import (
	"os"

	"github.com/AIwolfie/ApkFetch/pkg/ui"
	"github.com/spf13/cobra"
)

var (
	Version   = "1.0.0"
	Commit    = "dev"
	BuildDate = "2026-08-22"

	jsonFlag    bool
	verboseFlag bool
	quietFlag   bool
	noColorFlag bool

	term = ui.DefaultTerminal

	rootCmd = &cobra.Command{
		Use:     "apkfetch",
		Version: Version,
		Short:   "APKFetch ÃƒÆ’Ã‚Â¢ÃƒÂ¢Ã¢â‚¬Å¡Ã‚Â¬ÃƒÂ¢Ã¢â€šÂ¬Ã‚Â Cross-Platform Google Play Store Downloader CLI",
		Long: `APKFetch is a modern, cross-platform CLI tool for securely authenticating 
and downloading Android application packages (APK and Split APKs) directly 
from the Google Play Store.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if jsonFlag {
				term.SetJSON(true)
			}
			if quietFlag {
				term.SetQuiet(true)
			}
			if noColorFlag {
				term.SetNoColor(true)
			}
		},
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}
)

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		term.Error(err.Error())
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Output results in JSON format for automation")
	rootCmd.PersistentFlags().BoolVarP(&verboseFlag, "verbose", "v", false, "Enable verbose diagnostic output")
	rootCmd.PersistentFlags().BoolVarP(&quietFlag, "quiet", "q", false, "Suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&noColorFlag, "no-color", false, "Disable ANSI colored output")

	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(whoamiCmd)
	rootCmd.AddCommand(downloadCmd)
	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(deviceCmd)
	rootCmd.AddCommand(batchCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(versionCmd)
}
