package cmd

import (
	"github.com/AIwolfie/ApkFetch/pkg/auth"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out and remove stored Google credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		authMgr, err := auth.NewAuthManager(term)
		if err != nil {
			return err
		}

		if err := authMgr.Logout(); err != nil {
			if term.IsJSON() {
				term.JSON(map[string]interface{}{"status": "error", "message": err.Error()})
				return nil
			}
			term.Warn(err.Error())
			return nil
		}

		if term.IsJSON() {
			term.JSON(map[string]interface{}{"status": "success", "message": "logged out"})
			return nil
		}

		term.Success("Successfully logged out. Stored credentials removed.")
		return nil
	},
}

