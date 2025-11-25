package commands

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/johnweldon/git-all/internal/discover"
	"github.com/johnweldon/git-all/internal/executor"
)

var (
	showChanges      bool
	includeUntracked bool
)

func newDirtyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dirty",
		Short: "List repositories with uncommitted changes",
		Long: `Lists only repositories that have uncommitted changes or untracked files.
By default, only shows repository paths. Use --show-changes to include status output.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			repos, err := discoverRepos()
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			opts := getExecutorOptions()

			results := executor.Execute(ctx, repos, gitStatusPorcelain, opts)

			// Filter and print only dirty repos
			for _, result := range results {
				if result.Error != nil {
					if verbose {
						fmt.Printf("%s: Error: %v\n", result.Repo.Path, result.Error)
					}
					continue
				}

				// Check if repo is dirty
				if result.Output == "" {
					continue
				}

				// Filter out untracked files if requested
				if !includeUntracked {
					lines := strings.Split(result.Output, "\n")
					var tracked []string
					for _, line := range lines {
						if line == "" {
							continue
						}
						// Untracked files start with "??"
						if !strings.HasPrefix(line, "??") {
							tracked = append(tracked, line)
						}
					}
					if len(tracked) == 0 {
						continue
					}
				}

				// Print repo path
				fmt.Println(result.Repo.Path)

				// Optionally show changes
				if showChanges {
					fmt.Print(result.Output)
					if !strings.HasSuffix(result.Output, "\n") {
						fmt.Println()
					}
					fmt.Println()
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&showChanges, "show-changes", false, "Show status output for each dirty repo")
	cmd.Flags().BoolVar(&includeUntracked, "untracked", false, "Include repos with only untracked files")

	return cmd
}

func gitStatusPorcelain(ctx context.Context, repo discover.Repo) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repo.Path, "status", "--porcelain")
	output, err := cmd.CombinedOutput()
	return string(output), err
}
