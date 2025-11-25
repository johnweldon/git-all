package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/johnweldon/git-all/internal/discover"
	"github.com/johnweldon/git-all/internal/executor"
)

var (
	// Global flags
	startDir    string
	concurrency int
	verbose     bool
	stopOnError bool
)

// NewRootCmd creates the root command
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "git-all",
		Short: "Execute git commands across multiple repositories",
		Long: `git-all discovers git repositories recursively and executes commands across them in parallel.

This tool consolidates several git-*-all scripts into a single command with improved performance.`,
		SilenceUsage: true,
	}

	// Check environment variables for defaults
	if envStart := os.Getenv("GIT_ALL_START"); envStart != "" {
		startDir = envStart
	}
	if envConc := os.Getenv("GIT_ALL_CONCURRENCY"); envConc != "" {
		if val, err := strconv.Atoi(envConc); err == nil && val > 0 && val <= runtime.NumCPU()*2 {
			concurrency = val
		}
	}

	// Global flags
	rootCmd.PersistentFlags().StringVarP(&startDir, "start-dir", "d", startDir, "Starting directory for repository discovery")
	rootCmd.PersistentFlags().IntVarP(&concurrency, "concurrency", "c", concurrency,
		fmt.Sprintf("Number of parallel operations (0 = auto-detect, default on this system: %d cores)", runtime.NumCPU()))
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	rootCmd.PersistentFlags().BoolVar(&stopOnError, "stop-on-error", false, "Stop on first error")

	// Add subcommands
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newStatusCmd())
	rootCmd.AddCommand(newDirtyCmd())
	rootCmd.AddCommand(newIdentifyCmd())
	rootCmd.AddCommand(newFetchCmd())
	rootCmd.AddCommand(newPullCmd())
	rootCmd.AddCommand(newSearchCmd())

	return rootCmd
}

// Execute runs the root command with signal handling
func Execute() error {
	// Setup signal handling for graceful cancellation
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	rootCmd := NewRootCmd()
	rootCmd.SetContext(ctx)

	return rootCmd.ExecuteContext(ctx)
}

// discoverRepos discovers repositories based on global flags
func discoverRepos() ([]discover.Repo, error) {
	// Get additional ignore dirs from environment
	envIgnoreDirs, err := discover.GetIgnoreDirsFromEnv()
	if err != nil {
		return nil, fmt.Errorf("invalid GIT_ALL_IGNORE: %w", err)
	}

	// Warn if scanning from root
	if startDir == "/" {
		fmt.Fprintf(os.Stderr, "Warning: scanning from filesystem root may take a long time\n")
	}

	opts := discover.Options{
		StartDir:       startDir,
		IgnoreDirs:     envIgnoreDirs,
		FollowSymlinks: false, // Security: never follow symlinks
	}

	repos, errors := discover.FindRepos(opts)

	// Report non-fatal errors if verbose
	if verbose && len(errors) > 0 {
		fmt.Fprintf(os.Stderr, "Encountered %d errors during discovery:\n", len(errors))
		for _, err := range errors {
			fmt.Fprintf(os.Stderr, "  %v\n", err)
		}
	}

	return repos, nil
}

// getExecutorOptions returns executor options based on global flags
func getExecutorOptions() executor.Options {
	return executor.Options{
		Concurrency: concurrency,
		Verbose:     verbose,
		StopOnError: stopOnError,
	}
}
