package commands

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/johnweldon/git-all/internal/discover"
	"github.com/johnweldon/git-all/internal/executor"
)

func newIdentifyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "identify",
		Short: "Show remotes for all repositories",
		Long:  `Shows configured remotes for all discovered repositories.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			repos, err := discoverRepos()
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			opts := getExecutorOptions()

			// Print results as they stream in
			for result := range executor.Execute(ctx, repos, gitRemote, opts) {
				fmt.Println(result.Repo.Path)
				if result.Error != nil {
					fmt.Printf("Error: %v\n", result.Error)
				} else if result.Output != "" {
					fmt.Print(result.Output)
				} else {
					fmt.Println("  (no remotes)")
				}
				fmt.Println()
			}

			return nil
		},
	}
}

func gitRemote(ctx context.Context, repo discover.Repo) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repo.Path, "remote", "-v")
	output, err := cmd.CombinedOutput()
	return string(output), err
}
