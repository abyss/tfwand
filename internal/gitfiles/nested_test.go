package gitfiles_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/abyss/tfwand/internal/gitfiles"
)

// newRepoWithWorktree builds a git repo with one commit and a linked worktree at
// <root>/.worktrees/feat that holds its own .tf file. It returns the repo root.
func newRepoWithWorktree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	initGitRepo(t, root)
	must(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("hi"), 0o644))
	gitExec(t, root, "add", "README.md")
	gitExec(t, root, "commit", "-m", "init")
	gitExec(t, root, "worktree", "add", filepath.Join(".worktrees", "feat"), "-b", "feat")

	wtStack := filepath.Join(root, ".worktrees", "feat", "stack")
	must(t, os.MkdirAll(wtStack, 0o755))
	must(t, os.WriteFile(filepath.Join(wtStack, "main.tf"), []byte(`resource "null_resource" "x" {}`), 0o644))
	return root
}

func TestChangedDirsSkipsNestedWorktrees(t *testing.T) {
	t.Run("an untracked linked worktree is not scanned", func(t *testing.T) {
		root := newRepoWithWorktree(t)

		own := filepath.Join(root, "stack")
		must(t, os.MkdirAll(own, 0o755))
		must(t, os.WriteFile(filepath.Join(own, "main.tf"), []byte(`resource "null_resource" "y" {}`), 0o644))

		got, err := gitfiles.ChangedDirs(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0] != "stack" {
			t.Errorf("expected [stack], got %v", got)
		}
	})

	t.Run("running inside the worktree reports its own changes", func(t *testing.T) {
		root := newRepoWithWorktree(t)
		wt := filepath.Join(root, ".worktrees", "feat")

		got, err := gitfiles.ChangedDirs(wt)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0] != "stack" {
			t.Errorf("expected [stack], got %v", got)
		}
	})
}
