package commands

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/johnweldon/git-all/internal/discover"
	"github.com/johnweldon/git-all/internal/executor"
)

var searchPattern string

func newSearchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <pattern>",
		Short: "Search for pattern across all commits in all repositories",
		Long: `Searches for a pattern using git grep across all commits in all discovered repositories.
IMPORTANT: This uses 'git grep --all' which requires Git 2.31+.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			searchPattern = args[0]

			repos, err := discoverRepos()
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			opts := getExecutorOptions()

			results := executor.Execute(ctx, repos, gitGrep, opts)

			// Print results
			for _, result := range results {
				if result.Output == "" && result.Error == nil {
					// No matches, skip
					continue
				}

				fmt.Println(result.Repo.Path)
				if result.Error != nil {
					// gitGrep already filters out "no matches" (exit code 1)
					// so any error here is a real error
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

func gitGrep(ctx context.Context, repo discover.Repo) (string, error) {
	// SAFE: Use git grep --all (Git 2.31+) to avoid shell pipelines
	// Alternative for older git: use git log -p --all -S<pattern>
	cmd := exec.CommandContext(ctx, "git", "-C", repo.Path, "grep",
		"--break", "--heading", "--line-number", "--full-name",
		"-e", searchPattern, "--all")

	output, err := cmd.CombinedOutput()
	// git grep returns exit code 1 when no matches found
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			// No matches - not an error
			return "", nil
		}
		// Real error (git not found, invalid repo, etc.)
		return "", err
	}

	return string(output), nil
}
