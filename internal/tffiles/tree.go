package tffiles

import (
	"os"
	"path/filepath"
)

// IsNestedTree reports whether dir is the root of a linked git worktree or a
// submodule. Both mark their root with a .git file that points at the real git
// directory, while an ordinary repository has a .git directory.
//
// Recursive walks skip nested trees so a run from a main checkout does not
// rewrite or apply files that belong to another worktree's session.
func IsNestedTree(dir string) bool {
	info, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil && !info.IsDir()
}
