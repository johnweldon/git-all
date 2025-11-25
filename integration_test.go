package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Test helper functions

func buildTestBinary(t *testing.T) (path string, cleanup func()) {
	t.Helper()
	binaryPath := filepath.Join(t.TempDir(), "git-all-test")
	buildCmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/git-all")
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	return binaryPath, func() { os.Remove(binaryPath) }
}

func createTestRepo(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("failed to create directory %s: %v", path, err)
	}
	if err := exec.Command("git", "init", path).Run(); err != nil {
		t.Fatalf("failed to init repo %s: %v", path, err)
	}
}

func configureGitUser(t *testing.T, repoPath string) {
	t.Helper()
	if err := exec.Command("git", "-C", repoPath, "config", "user.email", "test@test.com").Run(); err != nil {
		t.Fatalf("failed to config email for %s: %v", repoPath, err)
	}
	if err := exec.Command("git", "-C", repoPath, "config", "user.name", "Test User").Run(); err != nil {
		t.Fatalf("failed to config name for %s: %v", repoPath, err)
	}
}

func TestIntegration_ListCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	binaryPath, cleanup := buildTestBinary(t)
	defer cleanup()

	// Create test directory with repos
	tmpDir := t.TempDir()
	repo1 := filepath.Join(tmpDir, "repo1")
	repo2 := filepath.Join(tmpDir, "nested", "repo2")
	createTestRepo(t, repo1)
	createTestRepo(t, repo2)

	// Run list command
	cmd := exec.Command(binaryPath, "list", "--start-dir", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("list command failed: %v\nOutput: %s", err, output)
	}

	// Verify output contains both repos
	outputStr := string(output)
	if !strings.Contains(outputStr, repo1) {
		t.Errorf("output missing repo1: %s", outputStr)
	}
	if !strings.Contains(outputStr, repo2) {
		t.Errorf("output missing repo2: %s", outputStr)
	}
}

func TestIntegration_DirtyCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	binaryPath, cleanup := buildTestBinary(t)
	defer cleanup()

	// Create test directory with repos
	tmpDir := t.TempDir()
	cleanRepo := filepath.Join(tmpDir, "clean")
	dirtyRepo := filepath.Join(tmpDir, "dirty")
	createTestRepo(t, cleanRepo)
	createTestRepo(t, dirtyRepo)

	// Configure git user for commits
	configureGitUser(t, cleanRepo)
	configureGitUser(t, dirtyRepo)

	// Make clean repo clean (commit something)
	if err := os.WriteFile(filepath.Join(cleanRepo, "file.txt"), []byte("content"), 0o644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	if err := exec.Command("git", "-C", cleanRepo, "add", ".").Run(); err != nil {
		t.Fatalf("failed to add files: %v", err)
	}
	if err := exec.Command("git", "-C", cleanRepo, "commit", "-m", "initial").Run(); err != nil {
		t.Fatalf("failed to commit: %v", err)
	}

	// Make dirty repo dirty (create uncommitted file)
	if err := os.WriteFile(filepath.Join(dirtyRepo, "dirty.txt"), []byte("dirty"), 0o644); err != nil {
		t.Fatalf("failed to write dirty file: %v", err)
	}

	// Run dirty command with --untracked to include untracked files
	cmd := exec.Command(binaryPath, "dirty", "--untracked", "--start-dir", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("dirty command failed: %v\nOutput: %s", err, output)
	}

	// Verify output contains only dirty repo
	outputStr := string(output)
	if strings.Contains(outputStr, cleanRepo) {
		t.Errorf("output contains clean repo (should be excluded): %s", outputStr)
	}
	if !strings.Contains(outputStr, dirtyRepo) {
		t.Errorf("output missing dirty repo: %s", outputStr)
	}
}

func TestIntegration_StatusCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	binaryPath, cleanup := buildTestBinary(t)
	defer cleanup()

	// Create test directory with repo
	tmpDir := t.TempDir()
	repo := filepath.Join(tmpDir, "repo")
	createTestRepo(t, repo)

	// Run status command
	cmd := exec.Command(binaryPath, "status", "--start-dir", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("status command failed: %v\nOutput: %s", err, output)
	}

	// Verify output contains repo path
	outputStr := string(output)
	if !strings.Contains(outputStr, repo) {
		t.Errorf("output missing repo path: %s", outputStr)
	}
}

func TestIntegration_IgnoresNodeModules(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	binaryPath, cleanup := buildTestBinary(t)
	defer cleanup()

	// Create test directory with repos
	tmpDir := t.TempDir()
	normalRepo := filepath.Join(tmpDir, "repo")
	ignoredRepo := filepath.Join(tmpDir, "node_modules", "package")
	createTestRepo(t, normalRepo)
	createTestRepo(t, ignoredRepo)

	// Run list command
	cmd := exec.Command(binaryPath, "list", "--start-dir", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("list command failed: %v\nOutput: %s", err, output)
	}

	// Verify output contains normal repo but not ignored repo
	outputStr := string(output)
	if !strings.Contains(outputStr, normalRepo) {
		t.Errorf("output missing normal repo: %s", outputStr)
	}
	if strings.Contains(outputStr, ignoredRepo) {
		t.Errorf("output contains ignored repo (should be excluded): %s", outputStr)
	}
}

func TestIntegration_IdentifyCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	binaryPath, cleanup := buildTestBinary(t)
	defer cleanup()

	// Create test directory with repo
	tmpDir := t.TempDir()
	repo := filepath.Join(tmpDir, "repo")
	createTestRepo(t, repo)

	// Add remote
	if err := exec.Command("git", "-C", repo, "remote", "add", "origin", "https://github.com/test/repo.git").Run(); err != nil {
		t.Fatalf("failed to add remote: %v", err)
	}

	// Run identify command
	cmd := exec.Command(binaryPath, "identify", "--start-dir", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("identify command failed: %v\nOutput: %s", err, output)
	}

	// Verify output contains remote info
	outputStr := string(output)
	if !strings.Contains(outputStr, "origin") {
		t.Errorf("output missing remote name: %s", outputStr)
	}
	// Git may convert the URL format, so just check for github.com/test/repo
	if !strings.Contains(outputStr, "github.com") || !strings.Contains(outputStr, "test/repo") {
		t.Errorf("output missing remote URL components: %s", outputStr)
	}
}

func TestIntegration_SearchCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	binaryPath, cleanup := buildTestBinary(t)
	defer cleanup()

	// Create test directory with repo
	tmpDir := t.TempDir()
	repo := filepath.Join(tmpDir, "repo")
	createTestRepo(t, repo)
	configureGitUser(t, repo)

	// Create a file with searchable content and commit it
	testFile := filepath.Join(repo, "test.txt")
	testContent := "This is a test file with searchable KEYWORD content"
	if err := os.WriteFile(testFile, []byte(testContent), 0o644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	if err := exec.Command("git", "-C", repo, "add", "test.txt").Run(); err != nil {
		t.Fatalf("failed to git add: %v", err)
	}
	if err := exec.Command("git", "-C", repo, "commit", "-m", "Add test file").Run(); err != nil {
		t.Fatalf("failed to commit: %v", err)
	}

	// Run search command looking for KEYWORD
	cmd := exec.Command(binaryPath, "search", "KEYWORD", "--start-dir", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("search command failed: %v\nOutput: %s", err, output)
	}

	// Verify output contains repo path and search results
	outputStr := string(output)
	if !strings.Contains(outputStr, repo) {
		t.Errorf("output missing repo path: %s", outputStr)
	}
	if !strings.Contains(outputStr, "KEYWORD") {
		t.Errorf("output missing search keyword: %s", outputStr)
	}
	if !strings.Contains(outputStr, "test.txt") {
		t.Errorf("output missing filename: %s", outputStr)
	}
}
