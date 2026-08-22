package cmd

import (
	"errors"

	"github.com/AIwolfie/ApkFetch/pkg/auth"
	"github.com/spf13/cobra"
)

var (
	anonymousFlag bool
	tokenFlag     string
	emailFlag     string
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with your Google account or establish an anonymous guest session",
	Long: `Initiates a secure browser-based OAuth flow to authenticate with Google Play,
or creates an anonymous guest session for downloading public free applications.

Never prompts for or stores Google passwords in plaintext.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		term.Header("v" + Version)

		authMgr, err := auth.NewAuthManager(term)
		if err != nil {
			return err
		}

		var sess *auth.Session

		if anonymousFlag {
			sess, err = authMgr.LoginAnonymous(cmd.Context())
			if err != nil {
				term.ErrorDetails("Anonymous session initialization failed", err.Error())
				return err
			}
		} else if tokenFlag != "" {
			if emailFlag == "" {
				return errors.New("must specify --email when using --token")
			}
			sess, err = authMgr.LoginWithToken(cmd.Context(), emailFlag, tokenFlag)
			if err != nil {
				return err
			}
		} else {
			sess, err = authMgr.Login(cmd.Context())
			if err != nil {
				term.ErrorDetails("Authentication failed", err.Error())
				return err
			}
		}

		if term.IsJSON() {
			term.JSON(map[string]interface{}{
				"authenticated": true,
				"account":       sess.Account,
				"provider":      "Google Play",
				"auth_method":   sess.AuthMethod,
				"expires_at":    sess.ExpiresAt,
			})
			return nil
		}

		term.PrintBox("Authentication Successful", [][2]string{
			{"Account", sess.Account},
			{"Provider", "Google Play Store"},
			{"Auth Method", sess.AuthMethod},
			{"Security", "Encrypted Keyring"},
			{"Device Profile", sess.DeviceModel},
		})

		return nil
	},
}

func init() {
	loginCmd.Flags().BoolVarP(&anonymousFlag, "anonymous", "a", false, "Authenticate as anonymous guest for public free app downloads")
	loginCmd.Flags().StringVar(&tokenFlag, "token", "", "Provide Google Play auth token manually")
	loginCmd.Flags().StringVar(&emailFlag, "email", "", "Google account email when using --token")
}
