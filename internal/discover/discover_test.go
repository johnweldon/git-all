package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindRepos_EmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	opts := Options{StartDir: tmpDir}
	repos, errors := FindRepos(opts)

	if len(repos) != 0 {
		t.Errorf("expected 0 repos, got %d", len(repos))
	}
	if len(errors) != 0 {
		t.Errorf("expected 0 errors, got %d", len(errors))
	}
}

func TestFindRepos_SingleRepo(t *testing.T) {
	tmpDir := t.TempDir()
	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.Mkdir(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}

	opts := Options{StartDir: tmpDir}
	repos, _ := FindRepos(opts)

	if len(repos) != 1 {
		t.Errorf("expected 1 repo, got %d", len(repos))
	}
	if len(repos) > 0 && repos[0].Path != tmpDir {
		t.Errorf("expected path %s, got %s", tmpDir, repos[0].Path)
	}
}

func TestFindRepos_NestedRepos(t *testing.T) {
	tmpDir := t.TempDir()

	// Create nested structure
	repo1 := filepath.Join(tmpDir, "repo1")
	repo2 := filepath.Join(tmpDir, "nested", "repo2")
	os.MkdirAll(repo1, 0o755)
	os.MkdirAll(repo2, 0o755)
	os.Mkdir(filepath.Join(repo1, ".git"), 0o755)
	os.Mkdir(filepath.Join(repo2, ".git"), 0o755)

	opts := Options{StartDir: tmpDir}
	repos, _ := FindRepos(opts)

	if len(repos) != 2 {
		t.Errorf("expected 2 repos, got %d", len(repos))
	}
}

func TestFindRepos_IgnoresDefaultDirs(t *testing.T) {
	tmpDir := t.TempDir()

	// Create repo in node_modules (should be ignored)
	nodeModules := filepath.Join(tmpDir, "node_modules", "repo")
	os.MkdirAll(nodeModules, 0o755)
	os.Mkdir(filepath.Join(nodeModules, ".git"), 0o755)

	// Create repo in root (should be found)
	rootRepo := filepath.Join(tmpDir, "repo")
	os.MkdirAll(rootRepo, 0o755)
	os.Mkdir(filepath.Join(rootRepo, ".git"), 0o755)

	opts := Options{StartDir: tmpDir}
	repos, _ := FindRepos(opts)

	if len(repos) != 1 {
		t.Errorf("expected 1 repo (node_modules should be ignored), got %d", len(repos))
	}
	if len(repos) > 0 && repos[0].Path != rootRepo {
		t.Errorf("expected path %s, got %s", rootRepo, repos[0].Path)
	}
}

func TestFindRepos_CustomIgnoreDirs(t *testing.T) {
	tmpDir := t.TempDir()

	// Create repo in custom ignored dir
	ignored := filepath.Join(tmpDir, "vendor", "repo")
	os.MkdirAll(ignored, 0o755)
	os.Mkdir(filepath.Join(ignored, ".git"), 0o755)

	// Create repo in root
	rootRepo := filepath.Join(tmpDir, "repo")
	os.MkdirAll(rootRepo, 0o755)
	os.Mkdir(filepath.Join(rootRepo, ".git"), 0o755)

	opts := Options{
		StartDir:   tmpDir,
		IgnoreDirs: []string{"vendor"},
	}
	repos, _ := FindRepos(opts)

	if len(repos) != 1 {
		t.Errorf("expected 1 repo (vendor should be ignored), got %d", len(repos))
	}
}

func TestFindRepos_Worktree(t *testing.T) {
	tmpDir := t.TempDir()

	// Create worktree (where .git is a file, not directory)
	worktree := filepath.Join(tmpDir, "worktree")
	os.MkdirAll(worktree, 0o755)
	gitFile := filepath.Join(worktree, ".git")
	if err := os.WriteFile(gitFile, []byte("gitdir: /path/to/parent/.git/worktrees/worktree\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := Options{StartDir: tmpDir}
	repos, _ := FindRepos(opts)

	if len(repos) != 1 {
		t.Errorf("expected 1 repo (worktree), got %d", len(repos))
	}
	if len(repos) > 0 && repos[0].Path != worktree {
		t.Errorf("expected path %s, got %s", worktree, repos[0].Path)
	}
}

func TestFindRepos_BareRepo(t *testing.T) {
	tmpDir := t.TempDir()

	// Create bare repo structure
	bareRepo := filepath.Join(tmpDir, "bare.git")
	os.MkdirAll(bareRepo, 0o755)
	os.Mkdir(filepath.Join(bareRepo, "refs"), 0o755)
	os.Mkdir(filepath.Join(bareRepo, "objects"), 0o755)
	os.WriteFile(filepath.Join(bareRepo, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644)

	opts := Options{StartDir: tmpDir}
	repos, _ := FindRepos(opts)

	if len(repos) != 1 {
		t.Errorf("expected 1 repo (bare), got %d", len(repos))
	}
	if len(repos) > 0 && repos[0].Path != bareRepo {
		t.Errorf("expected path %s, got %s", bareRepo, repos[0].Path)
	}
}

func TestFindRepos_SymlinkSkipped(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a real repo
	realRepo := filepath.Join(tmpDir, "real")
	os.MkdirAll(realRepo, 0o755)
	os.Mkdir(filepath.Join(realRepo, ".git"), 0o755)

	// Create a symlink to a directory with a repo
	target := filepath.Join(tmpDir, "target")
	os.MkdirAll(target, 0o755)
	os.Mkdir(filepath.Join(target, ".git"), 0o755)

	symlink := filepath.Join(tmpDir, "symlink")
	if err := os.Symlink(target, symlink); err != nil {
		t.Skip("symlink creation failed (might not have permissions)")
	}

	opts := Options{
		StartDir:       tmpDir,
		FollowSymlinks: false,
	}
	repos, _ := FindRepos(opts)

	// Should find real repo and target, but not through symlink
	if len(repos) != 2 {
		t.Errorf("expected 2 repos (real and target, not symlink), got %d", len(repos))
	}
}

func TestFindRepos_SpacesInPath(t *testing.T) {
	tmpDir := t.TempDir()

	// Create repo with spaces in path
	repoPath := filepath.Join(tmpDir, "my repo", "sub dir")
	os.MkdirAll(repoPath, 0o755)
	os.Mkdir(filepath.Join(repoPath, ".git"), 0o755)

	opts := Options{StartDir: tmpDir}
	repos, _ := FindRepos(opts)

	if len(repos) != 1 {
		t.Errorf("expected 1 repo, got %d", len(repos))
	}
	if len(repos) > 0 && repos[0].Path != repoPath {
		t.Errorf("expected path %s, got %s", repoPath, repos[0].Path)
	}
}

func TestFindRepos_GitSymlinkSkipped(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a real .git directory elsewhere
	realGitDir := filepath.Join(tmpDir, "real.git")
	if err := os.MkdirAll(filepath.Join(realGitDir, "refs"), 0o755); err != nil {
		t.Fatalf("failed to create refs: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(realGitDir, "objects"), 0o755); err != nil {
		t.Fatalf("failed to create objects: %v", err)
	}
	if err := os.WriteFile(filepath.Join(realGitDir, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatalf("failed to create HEAD: %v", err)
	}

	// Create a repo directory with .git as a symlink
	repoDir := filepath.Join(tmpDir, "repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatalf("failed to create repo dir: %v", err)
	}
	gitSymlink := filepath.Join(repoDir, ".git")

	// Try to create symlink (skip test if not supported)
	if err := os.Symlink(realGitDir, gitSymlink); err != nil {
		t.Skip("cannot create symlinks on this system")
	}

	// Should not detect this as a repo (symlinks are skipped by security policy)
	opts := Options{StartDir: tmpDir}
	repos, _ := FindRepos(opts)

	// Verify the symlinked .git was not followed
	for _, repo := range repos {
		if repo.Path == repoDir {
			t.Errorf("repo with symlinked .git should not be detected (security risk): %s", repoDir)
		}
	}
}

func TestGetIgnoreDirsFromEnv_Valid(t *testing.T) {
	os.Setenv("GIT_ALL_IGNORE", "vendor:build:tmp")
	defer os.Unsetenv("GIT_ALL_IGNORE")

	dirs, err := GetIgnoreDirsFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"vendor", "build", "tmp"}
	if len(dirs) != len(expected) {
		t.Errorf("expected %d dirs, got %d", len(expected), len(dirs))
	}
	for i, dir := range expected {
		if i >= len(dirs) || dirs[i] != dir {
			t.Errorf("expected dir %s at index %d, got %s", dir, i, dirs[i])
		}
	}
}

func TestGetIgnoreDirsFromEnv_InvalidSlash(t *testing.T) {
	os.Setenv("GIT_ALL_IGNORE", "vendor:../bad")
	defer os.Unsetenv("GIT_ALL_IGNORE")

	_, err := GetIgnoreDirsFromEnv()
	if err == nil {
		t.Error("expected error for path with .., got nil")
	}
}

func TestGetIgnoreDirsFromEnv_InvalidParent(t *testing.T) {
	os.Setenv("GIT_ALL_IGNORE", "vendor:path/with/slash")
	defer os.Unsetenv("GIT_ALL_IGNORE")

	_, err := GetIgnoreDirsFromEnv()
	if err == nil {
		t.Error("expected error for path with /, got nil")
	}
}

func TestGetIgnoreDirsFromEnv_Empty(t *testing.T) {
	os.Unsetenv("GIT_ALL_IGNORE")

	dirs, err := GetIgnoreDirsFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(dirs) != 0 {
		t.Errorf("expected 0 dirs, got %d", len(dirs))
	}
}
