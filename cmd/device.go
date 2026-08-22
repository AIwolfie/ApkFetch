package cmd

import (
	"fmt"

	"github.com/AIwolfie/ApkFetch/pkg/config"
	"github.com/AIwolfie/ApkFetch/pkg/playstore"
	"github.com/spf13/cobra"
)

var deviceCmd = &cobra.Command{
	Use:   "device",
	Short: "Inspect and configure Android hardware device profiles",
}

var deviceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available Android device emulation profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _ := config.Load()
		current := cfg.DeviceModel

		if term.IsJSON() {
			term.JSON(playstore.DeviceProfiles)
			return nil
		}

		term.Header("v" + Version)
		term.Info("Available Device Profiles:\n")

		for name, p := range playstore.DeviceProfiles {
			prefix := "  "
			if name == current {
				prefix = "? "
			}
			term.Info(fmt.Sprintf("%s%s (%s, Android %s, SDK %d, ABIs: %v)",
				prefix, name, p.Manufacturer, p.PlatformVersion, p.SDKVersion, p.SupportedABIs))
		}

		term.Info(fmt.Sprintf("\nActive device profile: %s", current))
		term.Info("To switch: apkfetch device set \"Galaxy S23\"")
		return nil
	},
}

var deviceSetCmd = &cobra.Command{
	Use:   "set <device-name>",
	Short: "Set the active Android device emulation profile",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if _, ok := playstore.DeviceProfiles[name]; !ok {
			term.Error(fmt.Sprintf("Unknown device profile %q. Run 'apkfetch device list' for options.", name))
			return fmt.Errorf("unknown device %q", name)
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if err := cfg.Set("device_model", name); err != nil {
			return err
		}

		if term.IsJSON() {
			term.JSON(map[string]string{"status": "updated", "device_model": name})
			return nil
		}

		term.Success(fmt.Sprintf("Device profile set to: %s", name))
		return nil
	},
}

func init() {
	deviceCmd.AddCommand(deviceListCmd)
	deviceCmd.AddCommand(deviceSetCmd)
	rootCmd.AddCommand(deviceCmd)
}

