package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Check for APKFetch updates from GitHub releases",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !term.IsJSON() {
			term.Step("Checking for updates...")
		}

		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequestWithContext(cmd.Context(), "GET", "https://api.github.com/repos/apkfetch/apkfetch/releases/latest", nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "APKFetch/"+Version)

		resp, err := client.Do(req)
		if err != nil {
			term.Warn("Could not contact GitHub releases API.")
			return nil
		}
		defer resp.Body.Close()

		var rel struct {
			TagName string `json:"tag_name"`
			HTMLURL string `json:"html_url"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
			term.Info(fmt.Sprintf("Current version v%s is up to date.", Version))
			return nil
		}

		if term.IsJSON() {
			term.JSON(map[string]interface{}{
				"current_version": Version,
				"latest_version":  rel.TagName,
				"release_url":     rel.HTMLURL,
			})
			return nil
		}

		if rel.TagName != "" && rel.TagName != "v"+Version {
			term.Success(fmt.Sprintf("New version available: %s (current: v%s)", rel.TagName, Version))
			term.Info(fmt.Sprintf("Download from:\n  %s", rel.HTMLURL))
		} else {
			term.Success(fmt.Sprintf("APKFetch is up to date (v%s)", Version))
		}

		return nil
	},
}

