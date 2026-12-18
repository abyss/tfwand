package tffiles

import (
	"os"
	"path/filepath"
	"strings"
)

// IsLinkedWorktree reports whether dir is the root of a linked git worktree.
//
// A linked worktree and a submodule both mark their root with a .git file, while
// an ordinary repository has a .git directory. The file's gitdir: line tells them
// apart: a linked worktree points into a worktrees/ directory of the main
// repository's git dir, and a submodule points into modules/. A file that is
// missing, unreadable, or not in that form is not a linked worktree.
//
// Recursive walks skip linked worktrees so a run from a main checkout does not
// rewrite or apply files that belong to another worktree's session.
func IsLinkedWorktree(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return false
	}
	target, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
	if !ok {
		return false
	}
	return strings.Contains(strings.ReplaceAll(strings.TrimSpace(target), `\`, "/"), "/worktrees/")
}
