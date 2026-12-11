package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var updateDownloadTimeout time.Duration = cli.DefaultUpdateDownloadTimeout

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update multica to the latest version",
	RunE:  runUpdate,
}

func init() {
	updateCmd.Flags().DurationVar(&updateDownloadTimeout, "download-timeout", cli.DefaultUpdateDownloadTimeout, "Maximum time to wait for the release archive download")
}

func runUpdate(cmd *cobra.Command, _ []string) error {
	if updateDownloadTimeout <= 0 {
		return fmt.Errorf("download timeout must be greater than zero")
	}

	cfg, err := cli.LoadCLIConfigForProfile(resolveProfile(cmd))
	if err != nil {
		return err
	}
	repo, err := cli.ReleaseRepoForServer(cfg.ServerURL)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Current version: %s (commit: %s, built: %s)\n", version, commit, date)

	latest, err := cli.FetchLatestRelease(repo)
	if err != nil {
		return fmt.Errorf("could not check the latest version: %w", err)
	}
	latestVer := strings.TrimPrefix(latest.TagName, "v")
	currentVer := strings.TrimPrefix(version, "v")
	if currentVer == latestVer {
		fmt.Fprintln(os.Stderr, "Already up to date.")
		return nil
	}
	fmt.Fprintf(os.Stderr, "Latest version:  %s\n\n", latest.TagName)

	fmt.Fprintf(os.Stderr, "Downloading %s from %s...\n", latest.TagName, repo)
	output, err := cli.UpdateViaDownloadWithTimeout(repo, latest.TagName, updateDownloadTimeout)
	if err != nil {
		return fmt.Errorf("update failed: %w", err)
	}
	fmt.Fprintf(os.Stderr, "%s\nUpdate complete.\n", output)
	return nil
}
