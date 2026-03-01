package executor

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/johnweldon/git-all/internal/discover"
)

func collect(ch <-chan Result) []Result {
	var results []Result
	for r := range ch {
		results = append(results, r)
	}
	return results
}

func TestExecute_SingleRepo(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1", GitDir: "/test/repo1/.git"},
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		return "output", nil
	}

	opts := Options{Concurrency: 1}
	results := collect(Execute(context.Background(), repos, fn, opts))

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
	if results[0].Output != "output" {
		t.Errorf("expected output 'output', got %s", results[0].Output)
	}
	if results[0].Error != nil {
		t.Errorf("expected no error, got %v", results[0].Error)
	}
}

func TestExecute_MultipleRepos(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1"},
		{Path: "/test/repo2"},
		{Path: "/test/repo3"},
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		return repo.Path, nil
	}

	opts := Options{Concurrency: 2}
	results := collect(Execute(context.Background(), repos, fn, opts))

	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	// Verify all repos were processed
	paths := make(map[string]bool)
	for _, result := range results {
		paths[result.Output] = true
	}
	for _, repo := range repos {
		if !paths[repo.Path] {
			t.Errorf("repo %s was not processed", repo.Path)
		}
	}
}

func TestExecute_OneFailureDoesntStopOthers(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1"},
		{Path: "/test/repo2"},
		{Path: "/test/repo3"},
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		if repo.Path == "/test/repo2" {
			return "", errors.New("simulated error")
		}
		return "ok", nil
	}

	opts := Options{
		Concurrency: 1,
		StopOnError: false,
	}
	results := collect(Execute(context.Background(), repos, fn, opts))

	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	// Count successes and failures
	successes := 0
	failures := 0
	for _, result := range results {
		if result.Error != nil {
			failures++
		} else {
			successes++
		}
	}

	if successes != 2 {
		t.Errorf("expected 2 successes, got %d", successes)
	}
	if failures != 1 {
		t.Errorf("expected 1 failure, got %d", failures)
	}
}

func TestExecute_StopOnError(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1"},
		{Path: "/test/repo2"},
		{Path: "/test/repo3"},
	}

	callCount := 0
	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		callCount++
		if callCount == 1 {
			return "", errors.New("first error")
		}
		return "ok", nil
	}

	opts := Options{
		Concurrency: 1,
		StopOnError: true,
	}
	results := collect(Execute(context.Background(), repos, fn, opts))

	// Should stop after first error
	if len(results) == 0 {
		t.Error("expected at least 1 result")
	}
	if len(results) > 1 {
		// Might process a couple due to concurrency, but shouldn't process all
		if len(results) == len(repos) {
			t.Error("expected to stop early, but processed all repos")
		}
	}
}

func TestExecute_ContextCancellation(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1"},
		{Path: "/test/repo2"},
		{Path: "/test/repo3"},
		{Path: "/test/repo4"},
		{Path: "/test/repo5"},
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel before Execute to ensure cancellation

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		// Check if context is already cancelled
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(50 * time.Millisecond):
			return "ok", nil
		}
	}

	// Use higher concurrency to test that context cancellation stops workers
	opts := Options{Concurrency: 2}
	results := collect(Execute(ctx, repos, fn, opts))

	// With pre-cancelled context, we should get very few results
	// (some may have started before cancellation was detected)
	if len(results) == len(repos) {
		t.Error("expected cancellation to stop processing, but all repos were processed")
	}
	// At least some results should have context.Canceled error
	hasContextError := false
	for _, result := range results {
		if errors.Is(result.Error, context.Canceled) {
			hasContextError = true
			break
		}
	}
	if !hasContextError && len(results) > 0 {
		t.Error("expected at least one result with context.Canceled error")
	}
}

func TestExecute_Timeout(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1"},
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		select {
		case <-time.After(100 * time.Millisecond):
			return "completed", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}

	opts := Options{
		Concurrency: 1,
		Timeout:     10 * time.Millisecond,
	}
	results := collect(Execute(context.Background(), repos, fn, opts))

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
	if results[0].Error == nil {
		t.Error("expected timeout error, got nil")
	}
}

func TestExecute_PanicRecovery(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1"},
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		panic("simulated panic")
	}

	opts := Options{Concurrency: 1}
	results := collect(Execute(context.Background(), repos, fn, opts))

	// Should recover from panic and report it
	if len(results) != 1 {
		t.Errorf("expected 1 result (panic recovery), got %d", len(results))
	}

	// Check that the result has a panic error
	if len(results) > 0 && results[0].Error != nil {
		if !contains(results[0].Error.Error(), "panic") {
			t.Errorf("expected panic error, got: %v", results[0].Error)
		}
	} else {
		t.Error("expected panic to be recovered and reported as error")
	}
}

func TestExecute_EmptyRepoList(t *testing.T) {
	repos := []discover.Repo{}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		return "should not be called", nil
	}

	opts := Options{Concurrency: 1}
	results := collect(Execute(context.Background(), repos, fn, opts))

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestExecute_ConcurrencyDefaults(t *testing.T) {
	repos := []discover.Repo{
		{Path: "/test/repo1"},
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		return "ok", nil
	}

	// Test with zero concurrency (should use default)
	opts := Options{Concurrency: 0}
	results := collect(Execute(context.Background(), repos, fn, opts))

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestExecute_NetworkConcurrencyDefaults(t *testing.T) {
	// Just verify it doesn't panic with defaults
	repos := []discover.Repo{
		{Path: "/test/repo1"},
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		return "ok", nil
	}

	opts := Options{Concurrency: 0}
	_ = collect(Execute(context.Background(), repos, fn, opts))
}

func TestMin(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{1, 2, 1},
		{2, 1, 1},
		{5, 5, 5},
		{0, 10, 0},
		{-1, 1, -1},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("min(%d,%d)", tt.a, tt.b), func(t *testing.T) {
			got := min(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("min(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Benchmark tests

func BenchmarkExecute_Serial(b *testing.B) {
	repos := make([]discover.Repo, 100)
	for i := range repos {
		repos[i] = discover.Repo{Path: fmt.Sprintf("/test/repo%d", i)}
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		time.Sleep(1 * time.Millisecond) // Simulate some work
		return "output", nil
	}

	opts := Options{Concurrency: 1}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collect(Execute(context.Background(), repos, fn, opts))
	}
}

func BenchmarkExecute_Parallel(b *testing.B) {
	repos := make([]discover.Repo, 100)
	for i := range repos {
		repos[i] = discover.Repo{Path: fmt.Sprintf("/test/repo%d", i)}
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		time.Sleep(1 * time.Millisecond) // Simulate some work
		return "output", nil
	}

	opts := Options{Concurrency: runtime.NumCPU()}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collect(Execute(context.Background(), repos, fn, opts))
	}
}

func BenchmarkExecute_ParallelHeavy(b *testing.B) {
	repos := make([]discover.Repo, 100)
	for i := range repos {
		repos[i] = discover.Repo{Path: fmt.Sprintf("/test/repo%d", i)}
	}

	fn := func(ctx context.Context, repo discover.Repo) (string, error) {
		time.Sleep(10 * time.Millisecond) // Simulate heavier work
		return "output", nil
	}

	opts := Options{Concurrency: runtime.NumCPU()}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collect(Execute(context.Background(), repos, fn, opts))
	}
}
