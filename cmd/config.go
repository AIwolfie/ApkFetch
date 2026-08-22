package cmd

import (
	"fmt"

	"github.com/AIwolfie/ApkFetch/pkg/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage APKFetch configuration parameters",
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get configuration value for a key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		key := args[0]
		val, err := cfg.Get(key)
		if err != nil {
			term.Error(err.Error())
			return err
		}

		if term.IsJSON() {
			term.JSON(map[string]string{key: val})
			return nil
		}

		term.Info(val)
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set configuration value for a key",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		key := args[0]
		val := args[1]

		if err := cfg.Set(key, val); err != nil {
			term.Error(err.Error())
			return err
		}

		if term.IsJSON() {
			term.JSON(map[string]interface{}{"status": "updated", "key": key, "value": val})
			return nil
		}

		term.Success(fmt.Sprintf("Configuration updated: %s = %s", key, val))
		return nil
	},
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configuration keys and values",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if term.IsJSON() {
			term.JSON(cfg)
			return nil
		}

		term.PrintBox("APKFetch Configuration", [][2]string{
			{"download_directory", cfg.DownloadDirectory},
			{"verify_downloads", fmt.Sprintf("%t", cfg.VerifyDownloads)},
			{"default_abi", cfg.DefaultABI},
			{"auto_resume", fmt.Sprintf("%t", cfg.AutoResume)},
			{"max_retries", fmt.Sprintf("%d", cfg.MaxRetries)},
			{"timeout_seconds", fmt.Sprintf("%d", cfg.TimeoutSeconds)},
			{"locale", cfg.Locale},
			{"device_model", cfg.DeviceModel},
		})
		return nil
	},
}

func init() {
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configListCmd)
}

