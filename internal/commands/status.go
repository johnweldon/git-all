package commands

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/johnweldon/git-all/internal/discover"
	"github.com/johnweldon/git-all/internal/executor"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show status for all repositories",
		Long:  `Runs 'git status --short --branch --show-stash' in all discovered repositories.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			repos, err := discoverRepos()
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			opts := getExecutorOptions()

			results := executor.Execute(ctx, repos, gitStatus, opts)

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
}

func gitStatus(ctx context.Context, repo discover.Repo) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repo.Path, "status", "--short", "--branch", "--show-stash")
	output, err := cmd.CombinedOutput()
	return string(output), err
}
