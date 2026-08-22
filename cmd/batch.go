package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/apkfetch/apkfetch/pkg/auth"
	"github.com/apkfetch/apkfetch/pkg/playstore"
	"github.com/spf13/cobra"
)

var (
	concurrencyFlag int
	batchOutputFlag string
	bundleFlag      bool
)

var batchCmd = &cobra.Command{
	Use:   "batch <file-path>",
	Short: "Download multiple apps concurrently from a text file manifest",
	Long:  `Reads a file containing Google Play Store URLs or package names (one per line) and downloads them with a concurrent worker pool.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		file, err := os.Open(filePath)
		if err != nil {
			term.ErrorDetails("Cannot open batch file", err.Error())
			return err
		}
		defer file.Close()

		var packages []string
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" && !strings.HasPrefix(line, "#") {
				packages = append(packages, line)
			}
		}

		if len(packages) == 0 {
			term.Warn("No packages found in batch file.")
			return nil
		}

		term.Header("v" + Version)
		term.Step(fmt.Sprintf("Starting batch download of %d packages (workers: %d)...", len(packages), concurrencyFlag))

		authMgr, err := auth.NewAuthManager(term)
		if err != nil {
			return err
		}

		client, err := playstore.NewClient(authMgr, term)
		if err != nil {
			return err
		}

		jobs := make(chan string, len(packages))
		var wg sync.WaitGroup

		for w := 1; w <= concurrencyFlag; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for pkgInput := range jobs {
					pkgName, err := playstore.ParsePackageInput(pkgInput)
					if err != nil {
						term.Warn(fmt.Sprintf("Skipping %s: %v", pkgInput, err))
						continue
					}

					term.Info(fmt.Sprintf("Downloading %s...", pkgName))
					_, err = client.Download(
						cmd.Context(),
						pkgName,
						"",
						batchOutputFlag,
						"",
						false,
						nil,
						nil,
					)
					if err != nil {
						term.Warn(fmt.Sprintf("Failed %s: %v", pkgName, err))
					} else {
						term.Success(fmt.Sprintf("Finished %s", pkgName))
					}
				}
			}()
		}

		for _, pkg := range packages {
			jobs <- pkg
		}
		close(jobs)

		wg.Wait()
		term.Success("Batch download queue completed.")
		return nil
	},
}

func init() {
	batchCmd.Flags().IntVarP(&concurrencyFlag, "concurrency", "c", 3, "Number of concurrent download workers")
	batchCmd.Flags().StringVarP(&batchOutputFlag, "output", "o", "./downloads", "Destination directory for batch downloads")
	rootCmd.AddCommand(batchCmd)
}
