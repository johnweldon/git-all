package executor

import (
	"context"
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"github.com/johnweldon/git-all/internal/discover"
)

// Options configures parallel execution
type Options struct {
	Concurrency int           // Default: runtime.NumCPU()
	Verbose     bool          // Show detailed output
	StopOnError bool          // Stop on first error
	Timeout     time.Duration // Per-operation timeout
}

// Result contains the result of executing a function on a repository
type Result struct {
	Repo   discover.Repo
	Output string
	Error  error
}

// RepoFunc is a function that operates on a repository
type RepoFunc func(context.Context, discover.Repo) (string, error)

// Execute runs fn on each repo in parallel according to opts
// Returns results for all repos (or until first error if StopOnError is true)
func Execute(ctx context.Context, repos []discover.Repo, fn RepoFunc, opts Options) []Result {
	// Set defaults
	if opts.Concurrency <= 0 {
		opts.Concurrency = runtime.NumCPU()
	}

	// Create channels
	jobs := make(chan discover.Repo, opts.Concurrency)
	results := make(chan Result, len(repos))

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < opts.Concurrency; i++ {
		wg.Add(1)
		go worker(ctx, &wg, jobs, results, fn, opts)
	}

	// Send jobs
	go func() {
		for _, repo := range repos {
			select {
			case jobs <- repo:
			case <-ctx.Done():
				close(jobs)
				return
			}
		}
		close(jobs)
	}()

	// Wait for completion
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results with context awareness
	var allResults []Result
	for {
		select {
		case result, ok := <-results:
			if !ok {
				// Channel closed, all results collected
				return allResults
			}
			allResults = append(allResults, result)

			// Stop on first error if requested
			if opts.StopOnError && result.Error != nil {
				return allResults
			}
		case <-ctx.Done():
			// Context cancelled, return what we have
			return allResults
		}
	}
}

// worker processes jobs from the jobs channel
func worker(ctx context.Context, wg *sync.WaitGroup, jobs <-chan discover.Repo, results chan<- Result, fn RepoFunc, opts Options) {
	defer wg.Done()

	for repo := range jobs {
		// Process each repo in a closure with its own panic recovery
		func() {
			defer func() {
				// Recover from panics in worker functions
				if r := recover(); r != nil {
					// Send error result with repo information and stack trace
					select {
					case results <- Result{
						Repo:  repo,
						Error: fmt.Errorf("panic processing %s: %v\nstack:\n%s", repo.Path, r, debug.Stack()),
					}:
					case <-ctx.Done():
					}
				}
			}()

			// Check if context is cancelled
			select {
			case <-ctx.Done():
				return
			default:
			}

			// Execute function with timeout if specified
			opCtx := ctx
			var cancel context.CancelFunc
			if opts.Timeout > 0 {
				opCtx, cancel = context.WithTimeout(ctx, opts.Timeout)
			}

			output, err := fn(opCtx, repo)

			// Cancel timeout context immediately after use to prevent leak
			if cancel != nil {
				cancel()
			}

			result := Result{
				Repo:   repo,
				Output: output,
				Error:  err,
			}

			select {
			case results <- result:
			case <-ctx.Done():
				return
			}
		}()
	}
}
