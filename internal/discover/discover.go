package discover

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Repo represents a discovered git repository
type Repo struct {
	Path   string
	GitDir string
}

// Options configures repository discovery
type Options struct {
	StartDir       string
	IgnoreDirs     []string
	FollowSymlinks bool
}

// DefaultIgnoreDirs are directories to skip during discovery
var DefaultIgnoreDirs = []string{
	"node_modules",
	".terraform",
	"dist",
	".git",
	".idea",
}

// FindRepos discovers git repositories starting from opts.StartDir
// Returns discovered repos and any non-fatal errors encountered
func FindRepos(opts Options) ([]Repo, []error) {
	if opts.StartDir == "" {
		opts.StartDir = "."
	}

	// Build ignore set
	ignoreSet := make(map[string]bool)
	for _, dir := range DefaultIgnoreDirs {
		ignoreSet[dir] = true
	}
	for _, dir := range opts.IgnoreDirs {
		ignoreSet[dir] = true
	}

	var repos []Repo
	var errors []error

	err := filepath.WalkDir(opts.StartDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			// Record non-fatal errors (e.g., permission denied) and continue
			errors = append(errors, fmt.Errorf("%s: %w", path, err))
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !entry.IsDir() {
			return nil
		}

		// CRITICAL: Skip symlinks by default (security)
		if entry.Type()&fs.ModeSymlink != 0 {
			if !opts.FollowSymlinks {
				return filepath.SkipDir
			}
		}

		// Skip ignored directories
		if ignoreSet[entry.Name()] {
			return filepath.SkipDir
		}

		// Check if this is a git repository
		gitPath := filepath.Join(path, ".git")
		if repo := detectRepo(path, gitPath); repo != nil {
			repos = append(repos, *repo)
			// Don't descend into the repo's .git directory
			return nil
		}

		return nil
	})
	if err != nil {
		errors = append(errors, fmt.Errorf("walk error: %w", err))
	}

	return repos, errors
}

// detectRepo checks if path is a git repository and returns Repo if found
func detectRepo(path, gitPath string) *Repo {
	info, err := os.Lstat(gitPath)
	if err != nil {
		// No .git file/directory, check if it's a bare repo
		return detectBareRepo(path)
	}

	if info.Mode()&fs.ModeSymlink != 0 {
		// .git is a symlink, don't follow
		return nil
	}

	if info.IsDir() {
		// Normal repository with .git directory
		return &Repo{
			Path:   path,
			GitDir: gitPath,
		}
	}

	// .git is a file (worktree)
	return &Repo{
		Path:   path,
		GitDir: gitPath,
	}
}

// detectBareRepo checks if path is a bare git repository
func detectBareRepo(path string) *Repo {
	// Bare repos have HEAD file, refs directory, and objects directory in the root
	// Check that refs and objects are directories, not files (more robust)
	refsInfo, err1 := os.Stat(filepath.Join(path, "refs"))
	objectsInfo, err2 := os.Stat(filepath.Join(path, "objects"))

	if err1 == nil && err2 == nil &&
		refsInfo.IsDir() && objectsInfo.IsDir() &&
		fileExists(filepath.Join(path, "HEAD")) {
		return &Repo{
			Path:   path,
			GitDir: path,
		}
	}

	return nil
}

// fileExists checks if a file or directory exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// GetIgnoreDirsFromEnv parses GIT_ALL_IGNORE environment variable
// Returns additional directories to ignore (validates input)
func GetIgnoreDirsFromEnv() ([]string, error) {
	envIgnore := os.Getenv("GIT_ALL_IGNORE")
	if envIgnore == "" {
		return nil, nil
	}

	var dirs []string
	for _, dir := range strings.Split(envIgnore, ":") {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}

		// Validate: no path separators or parent directory references
		if strings.Contains(dir, "/") || strings.Contains(dir, "..") {
			return nil, fmt.Errorf("invalid ignore pattern %q: cannot contain / or ..", dir)
		}

		dirs = append(dirs, dir)
	}

	return dirs, nil
}
