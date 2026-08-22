package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/AIwolfie/ApkFetch/pkg/auth"
	"github.com/AIwolfie/ApkFetch/pkg/downloader"
	"github.com/AIwolfie/ApkFetch/pkg/playstore"
	"github.com/spf13/cobra"
)

var (
	outputDirFlag string
	filenameFlag  string
	abiFlag       string
	yesFlag       bool
	forceFlag     bool
	bundleOutFlag bool
	splitFlag     bool
)

var downloadCmd = &cobra.Command{
	Use:   "download <google-play-url | package-name>",
	Short: "Download application package (.apk) from Google Play Store",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		input := args[0]

		if !term.IsJSON() {
			term.Header("v" + Version)
			term.Step("Parsing Google Play URL...")
		}

		pkgName, err := playstore.ParsePackageInput(input)
		if err != nil {
			term.ErrorDetails("Invalid input", err.Error())
			return err
		}

		if !term.IsJSON() {
			term.Success(fmt.Sprintf("Package identified: %s", pkgName))
		}

		authMgr, err := auth.NewAuthManager(term)
		if err != nil {
			return err
		}

		// Ensure active or anonymous session
		_, err = authMgr.GetValidSession(cmd.Context())
		if err != nil {
			term.Error("Failed to initialize session. Run: apkfetch login")
			return err
		}

		client, err := playstore.NewClient(authMgr, term)
		if err != nil {
			return err
		}

		if !term.IsJSON() {
			term.Step("Searching Google Play Store...")
		}

		meta, err := client.GetApp(cmd.Context(), pkgName)
		if err != nil {
			term.ErrorDetails("Failed to fetch application details", err.Error())
			return err
		}

		if !term.IsJSON() {
			term.PrintBox(meta.Name, [][2]string{
				{"Package", meta.Package},
				{"Version", meta.Version},
				{"Developer", meta.Developer},
				{"Source", meta.Source},
			})
			term.Step("Checking account access & device delivery...")
		}

		hasAccess, accessErr := client.CheckAccess(cmd.Context(), pkgName)
		if accessErr != nil && !hasAccess {
			term.ErrorDetails("Application access check failed", accessErr.Error())
			return accessErr
		}

		if !term.IsJSON() {
			term.Step("Preparing download...")
		}

		var currentProgressBar *downloader.ProgressBar

		onFileStart := func(filename string, size int64) {
			if !term.IsJSON() {
				term.Info(fmt.Sprintf("Downloading %s (%s)...", filename, downloader.FormatBytes(size)))
				currentProgressBar = downloader.NewProgressBar(filename, size, os.Stdout, quietFlag)
			}
		}

		onProgress := func(current, total int64, speed float64) {
			if currentProgressBar != nil {
				currentProgressBar.Update(current)
			}
		}

		// By default download single APK, unless user explicitly specifies --split
		result, err := client.Download(
			cmd.Context(),
			pkgName,
			abiFlag,
			outputDirFlag,
			filenameFlag,
			forceFlag,
			splitFlag,
			onFileStart,
			onProgress,
		)

		if currentProgressBar != nil {
			currentProgressBar.Finish()
		}

		if err != nil {
			term.ErrorDetails("Unable to complete Google Play download request", err.Error())
			return err
		}

		// Bundle into .apks if requested
		if bundleOutFlag && splitFlag && result.IsSplit {
			apksPath := filepath.Join(filepath.Dir(result.OutputDir), fmt.Sprintf("%s.apks", pkgName))
			if bundleErr := playstore.CreateAPKSBundle(result.OutputDir, apksPath); bundleErr == nil {
				result.Files = append(result.Files, apksPath)
				if !term.IsJSON() {
					term.Success(fmt.Sprintf("Created APKS bundle: %s", apksPath))
				}
			}
		}

		if term.IsJSON() {
			term.JSON(map[string]interface{}{
				"status":      "success",
				"package":     result.PackageName,
				"version":     result.VersionName,
				"output_path": result.OutputDir,
				"files":       result.Files,
				"total_size":  result.TotalBytes,
				"source":      "Google Play Store",
			})
			return nil
		}

		term.Success("Download verified and complete")
		term.Info("\nSaved to:\n  " + result.OutputDir)

		return nil
	},
}

func init() {
	downloadCmd.Flags().StringVarP(&outputDirFlag, "output", "o", "", "Destination directory for downloaded packages (defaults to config: ./downloads)")
	downloadCmd.Flags().StringVarP(&filenameFlag, "filename", "f", "", "Custom filename for single APK output (e.g. app.apk)")
	downloadCmd.Flags().StringVar(&abiFlag, "abi", "", "Target Android device ABI (arm64-v8a, armeabi-v7a, x86, x86_64)")
	downloadCmd.Flags().BoolVarP(&yesFlag, "yes", "y", false, "Automatically accept prompts")
	downloadCmd.Flags().BoolVar(&forceFlag, "force", false, "Overwrite existing downloaded files")
	downloadCmd.Flags().BoolVar(&splitFlag, "split", false, "Download all split APK components into a directory instead of single standalone APK")
	downloadCmd.Flags().BoolVar(&bundleOutFlag, "bundle", false, "Pack split APKs into a single .apks archive file")
}
