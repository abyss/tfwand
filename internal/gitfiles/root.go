package gitfiles

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// RepoRoot returns the absolute root of the git repository containing path.
//
// The result is passed through filepath.EvalSymlinks so callers get a fully
// resolved path. This matters on macOS, where git resolves symlinks in its
// output (e.g. reporting /private/var/... for a path under /var/...), which
// would otherwise disagree with paths callers have already resolved via
// filepath.EvalSymlinks themselves.
func RepoRoot(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = abs
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse: %w", err)
	}

	root := strings.TrimSpace(string(out))

	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	return resolved, nil
}

// MainRoot returns the absolute root of the main worktree of the repository
// containing path. Inside the main checkout it equals RepoRoot. Inside a linked
// worktree it returns the main checkout instead of the linked tree.
//
// When the repository is bare there is no main worktree, so MainRoot falls back
// to RepoRoot. The result is passed through filepath.EvalSymlinks for the same
// reason as RepoRoot.
func MainRoot(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	cmd.Dir = abs
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git worktree list: %w", err)
	}

	main, bare := firstWorktree(string(out))
	if main == "" || bare {
		return RepoRoot(path)
	}
	return filepath.EvalSymlinks(main)
}

// firstWorktree parses the first record of `git worktree list --porcelain`, which
// git documents as the main worktree. It returns its path and whether it is bare.
func firstWorktree(porcelain string) (path string, bare bool) {
	for _, line := range strings.Split(porcelain, "\n") {
		switch {
		case line == "":
			if path != "" {
				return path, bare
			}
		case strings.HasPrefix(line, "worktree ") && path == "":
			path = strings.TrimPrefix(line, "worktree ")
		case line == "bare":
			bare = true
		}
	}
	return path, bare
}
