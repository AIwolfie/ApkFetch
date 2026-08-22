package cmd

import (
	"github.com/AIwolfie/ApkFetch/pkg/auth"
	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Check current authentication status and account details",
	RunE: func(cmd *cobra.Command, args []string) error {
		authMgr, err := auth.NewAuthManager(term)
		if err != nil {
			return err
		}

		info, err := authMgr.WhoAmI()
		if err != nil {
			return err
		}

		if term.IsJSON() {
			term.JSON(info)
			return nil
		}

		if !info.Authenticated {
			term.Info("Authenticated: No")
			term.Info("Provider: Google Play")
			term.Info("\nTo authenticate, run:\n  apkfetch login")
			return nil
		}

		term.Info("Authenticated: Yes")
		term.Info("Account: " + info.Account)
		term.Info("Provider: " + info.Provider)
		if info.DeviceModel != "" {
			term.Info("Device Profile: " + info.DeviceModel)
		}
		if info.GSFID != "" {
			term.Info("GSF Android ID: " + info.GSFID)
		}
		return nil
	},
}

