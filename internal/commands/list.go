package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all discovered git repositories",
		Long:  `Discovers and lists all git repositories under the starting directory.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			repos, err := discoverRepos()
			if err != nil {
				return err
			}

			// Simply print repo paths
			for _, repo := range repos {
				fmt.Println(repo.Path)
			}

			return nil
		},
	}
}
