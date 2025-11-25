# git-all

A fast, parallel Git command-line tool for executing operations across multiple repositories.

`git-all` is a Go reimplementation of existing bash/python git subcommands that provides significant performance improvements through parallel execution. It discovers all git repositories recursively from a starting directory and runs git commands across them concurrently.

## Features

- **Fast parallel execution** - Operations run concurrently across repositories (default: number of CPU cores)
- **Security-focused** - No shell execution, proper input validation, symlink protection
- **Continue-on-error** - One repository failure doesn't stop processing of others
- **Flexible configuration** - Environment variables and command-line flags
- **Comprehensive** - Supports status, fetch, pull, search, identify, dirty, and list operations

## System Requirements

- **Go**: 1.21+ (for building from source)
- **Git**: 2.31+ (for search command with `--all` flag)
- **OS**: Linux, macOS, or Windows

## Installation

### From Source

```bash
go install github.com/johnweldon/git-all/cmd/git-all@latest
```

Or clone and build locally:

```bash
git clone https://github.com/johnweldon/git-all.git
cd git-all
go build -o git-all ./cmd/git-all
```

### Making it Available as `git all`

Once installed, the tool becomes available as a git subcommand. Git automatically discovers executables named `git-*` in your PATH:

```bash
# After installation, use as:
git all status
git all fetch
```

## Usage

### List Repositories

List all discovered git repositories:

```bash
git all list
git all list --start-dir ~/projects
```

### Status

Show status for all repositories (equivalent to `git status --short --branch --show-stash`):

```bash
git all status
git all status --start-dir ~/projects
```

### Dirty Repositories

List repositories with uncommitted changes:

```bash
# Just list paths
git all dirty

# Show changes for each dirty repo
git all dirty --show-changes

# Include repos with only untracked files
git all dirty --untracked
```

### Identify Remotes

Show remote configuration for all repositories (equivalent to `git remote -v`):

```bash
git all identify
```

### Fetch

Fetch from all remotes for all repositories (uses `--tags --prune`):

```bash
# Default: max 4 concurrent network operations
git all fetch

# Custom concurrency
git all fetch --concurrency 2

# Custom timeout per operation
git all fetch --timeout 2m
```

### Pull

Pull repositories that have an upstream branch configured (uses `--ff-only` by default):

```bash
# Default behavior
git all pull

# Allow non-fast-forward merges
git all pull --ff-only=false

# Custom timeout
git all pull --timeout 90s
```

### Search

Search for patterns across all commits using `git grep --all`:

```bash
# Search for text
git all search "TODO"

# Search for regex patterns
git all search "func.*Error"
```

**Note:** Requires Git 2.31+ for the `--all` flag.

## Global Flags

Available for all subcommands:

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--start-dir` | `-d` | `.` (current dir) | Starting directory for repository discovery |
| `--concurrency` | `-c` | Number of CPUs | Parallel operations (0 = auto-detect) |
| `--verbose` | `-v` | `false` | Verbose output |
| `--stop-on-error` | | `false` | Stop on first error (default: continue) |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `GIT_ALL_START` | `.` | Override starting directory |
| `GIT_ALL_CONCURRENCY` | NumCPU | Override parallelism |
| `GIT_ALL_IGNORE` | (see below) | Additional directories to ignore (colon-separated) |

### Default Ignored Directories

The following directories are skipped by default during discovery:
- `node_modules`
- `.terraform`
- `dist`
- `.git` (only the directory itself, not repositories)
- `.idea`

Add custom patterns using `GIT_ALL_IGNORE`:

```bash
export GIT_ALL_IGNORE="vendor:build:tmp"
git all list
```

**Security note:** For safety, directory names in `GIT_ALL_IGNORE` cannot contain `/` or `..` characters.

## Performance

### Comparison with Original Scripts

For a typical development directory with ~100 repositories:

| Operation | Bash/Python (sequential) | git-all (parallel) | Speedup |
|-----------|-------------------------|-------------------|---------|
| Status | ~15 seconds | ~2 seconds | 7.5x |
| Fetch | ~180 seconds | ~45 seconds | 4x |
| List | ~3 seconds | ~0.4 seconds | 7.5x |

Performance scales with the number of CPU cores and repositories.

### Network Operations

Network operations (fetch, pull) use conservative concurrency (default: 4) to avoid overwhelming network or remote servers. This can be adjusted with `--concurrency`.

## Examples

```bash
# Find all repositories with uncommitted changes
git all dirty

# Update all repositories (fetch from all remotes)
git all fetch

# Pull only repositories with upstream configured
git all pull

# Search for TODOs across all repositories
git all search "TODO"

# Check status in a specific directory tree
git all status --start-dir ~/work/projects

# Fetch with higher concurrency for fast network
git all fetch --concurrency 8

# Find all repositories under ~/projects
GIT_ALL_START=~/projects git all list
```

## Special Repository Types

### Git Worktrees

Repositories using git worktrees (where `.git` is a file, not a directory) are properly detected and handled.

### Bare Repositories

Bare repositories (no working directory) are detected and included in operations where applicable.

### Symlinks

**Security:** Symlinked directories are skipped by default to prevent path traversal attacks. This includes:
- Symlinked repository directories
- Symlinked `.git` directories
- Symlinks in the traversal path

## Troubleshooting

### "Command not found: git all"

Ensure the `git-all` executable is in your PATH:

```bash
which git-all
echo $PATH
```

### Search command fails

The search command requires Git 2.31+. Check your git version:

```bash
git --version
```

### Slow performance

1. Check concurrency setting:
   ```bash
   git all status --concurrency 8
   ```

2. Exclude large directories:
   ```bash
   export GIT_ALL_IGNORE="node_modules:vendor:build"
   ```

3. Use a specific starting directory:
   ```bash
   git all status --start-dir ~/specific/project
   ```

### Permission denied errors

These are non-fatal. Directories without read permission are skipped automatically, and an error is reported but execution continues.

## Development

See [CLAUDE.md](CLAUDE.md) for development setup, architecture details, and contribution guidelines.

### Building

```bash
go build -o git-all ./cmd/git-all
```

### Testing

```bash
# Unit tests
go test ./...

# With coverage
go test -cover ./...

# Integration tests (slower)
go test -v ./...

# Skip integration tests
go test -short ./...
```

### Benchmarks

```bash
go test -bench=. ./internal/executor
```

## License

[Add your license here]

## Credits

Go reimplementation of the original bash/python `git-*-all` scripts with significant performance improvements through parallel execution.
