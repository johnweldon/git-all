package commands

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/johnweldon/git-all/internal/discover"
	"github.com/johnweldon/git-all/internal/executor"
)

var fetchTimeout time.Duration

func newFetchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fetch",
		Short: "Fetch from all remotes for all repositories",
		Long:  `Runs 'git fetch --tags --prune' for each remote in all discovered repositories.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			repos, err := discoverRepos()
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			opts := getExecutorOptions()
			// Use lower concurrency for network operations (default: 4, max: 4)
			opts.Concurrency = adjustConcurrencyForNetwork(opts.Concurrency)
			opts.Timeout = fetchTimeout

			results := executor.Execute(ctx, repos, gitFetchAll, opts)

			// Print results
			for _, result := range results {
				fmt.Println(result.Repo.Path)
				if result.Error != nil {
					fmt.Printf("Error: %v\n", result.Error)
				} else if result.Output != "" {
					fmt.Print(result.Output)
				}
				fmt.Println()
			}

			return nil
		},
	}

	cmd.Flags().DurationVar(&fetchTimeout, "timeout", 60*time.Second,
		"Timeout for fetch operations")

	return cmd
}

func gitFetchAll(ctx context.Context, repo discover.Repo) (string, error) {
	// First, get list of remotes
	remoteCmd := exec.CommandContext(ctx, "git", "-C", repo.Path, "remote")
	remotesOutput, err := remoteCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to list remotes: %w", err)
	}

	remotes := strings.Fields(string(remotesOutput))
	if len(remotes) == 0 {
		return "(no remotes)\n", nil
	}

	var output strings.Builder
	for _, remote := range remotes {
		fmt.Fprintf(&output, "%s ... ", remote)
		cmd := exec.CommandContext(ctx, "git", "-C", repo.Path, "fetch", "--tags", "--prune", remote)
		fetchOutput, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Fprintf(&output, "failed: %v\n", err)
			if len(fetchOutput) > 0 {
				output.Write(fetchOutput)
			}
		} else {
			fmt.Fprint(&output, "ok\n")
		}
	}

	return output.String(), nil
}
