package commands

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/spf13/cobra"

	"github.com/johnweldon/git-all/internal/discover"
	"github.com/johnweldon/git-all/internal/executor"
)

var (
	ffOnly      bool
	pullTimeout time.Duration
)

func newPullCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pull",
		Short: "Pull repositories with upstream configured",
		Long: `Runs 'git pull' in repositories that have an upstream branch configured.
Uses --ff-only by default to prevent unexpected merges.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			repos, err := discoverRepos()
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			opts := getExecutorOptions()
			// Use lower concurrency for network operations (default: 4, max: 4)
			opts.Concurrency = adjustConcurrencyForNetwork(opts.Concurrency)
			opts.Timeout = pullTimeout

			results := executor.Execute(ctx, repos, gitPull, opts)

			// Print results
			for _, result := range results {
				if result.Output == "" && result.Error == nil {
					// Skipped (no upstream)
					continue
				}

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

	cmd.Flags().BoolVar(&ffOnly, "ff-only", true, "Only allow fast-forward merges")
	cmd.Flags().DurationVar(&pullTimeout, "timeout", 60*time.Second,
		"Timeout for pull operations")

	return cmd
}

func gitPull(ctx context.Context, repo discover.Repo) (string, error) {
	// Check if upstream is configured
	checkCmd := exec.CommandContext(ctx, "git", "-C", repo.Path, "rev-parse", "@{u}")
	if err := checkCmd.Run(); err != nil {
		// No upstream configured, skip silently
		return "", nil
	}

	// Pull with optional --ff-only
	args := []string{"-C", repo.Path, "pull"}
	if ffOnly {
		args = append(args, "--ff-only")
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}
