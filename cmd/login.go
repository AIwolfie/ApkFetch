package cmd

import (
	"github.com/apkfetch/apkfetch/pkg/auth"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with your Google account via secure browser login",
	Long: `Initiates a secure browser-based OAuth flow to authenticate with Google Play.
Opens your default browser to authorize APKFetch, and saves credentials securely 
in OS-native encrypted storage.

Never prompts for or stores Google passwords in plaintext.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		term.Header("v" + Version)

		authMgr, err := auth.NewAuthManager(term)
		if err != nil {
			return err
		}

		sess, err := authMgr.Login(cmd.Context())
		if err != nil {
			term.ErrorDetails("Authentication failed", err.Error())
			return err
		}

		if term.IsJSON() {
			term.JSON(map[string]interface{}{
				"authenticated": true,
				"account":       sess.Account,
				"provider":      "Google Play",
				"expires_at":    sess.ExpiresAt,
			})
			return nil
		}

		term.PrintBox("Authentication Successful", [][2]string{
			{"Account", sess.Account},
			{"Provider", "Google Play Store"},
			{"Security", "Encrypted Keyring"},
			{"Device", sess.DeviceModel},
		})

		return nil
	},
}
