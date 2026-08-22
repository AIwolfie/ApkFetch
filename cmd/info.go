package cmd

import (
	"fmt"

	"github.com/AIwolfie/ApkFetch/pkg/auth"
	"github.com/AIwolfie/ApkFetch/pkg/playstore"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <google-play-url | package-name>",
	Short: "Show metadata for a Google Play Store application without downloading",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		input := args[0]

		pkgName, err := playstore.ParsePackageInput(input)
		if err != nil {
			term.Error(err.Error())
			return err
		}

		if !term.IsJSON() {
			term.Header("v" + Version)
			term.Step("Searching Google Play Store for " + pkgName + "...")
		}

		authMgr, _ := auth.NewAuthManager(term)
		client, err := playstore.NewClient(authMgr, term)
		if err != nil {
			return err
		}

		meta, err := client.GetApp(cmd.Context(), pkgName)
		if err != nil {
			term.ErrorDetails(fmt.Sprintf("Failed to fetch metadata for %q", pkgName), err.Error())
			return err
		}

		if term.IsJSON() {
			term.JSON(meta)
			return nil
		}

		rows := [][2]string{
			{"Package", meta.Package},
			{"Version", meta.Version},
			{"Developer", meta.Developer},
			{"Category", meta.Category},
			{"Price", meta.Price},
			{"Source", meta.Source},
		}
		if meta.Rating != "" {
			rows = append(rows, [2]string{"Rating", meta.Rating})
		}

		term.PrintBox(meta.Name, rows)
		return nil
	},
}

