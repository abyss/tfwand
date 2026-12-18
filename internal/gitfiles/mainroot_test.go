package gitfiles_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/abyss/tfwand/internal/gitfiles"
)

func resolved(t *testing.T, path string) string {
	t.Helper()
	out, err := filepath.EvalSymlinks(path)
	must(t, err)
	return out
}

func TestMainRoot(t *testing.T) {
	t.Run("in the main checkout it equals the repo root", func(t *testing.T) {
		root := newRepoWithWorktree(t)

		got, err := gitfiles.MainRoot(root)
		if err != nil {
			t.Fatal(err)
		}
		if want := resolved(t, root); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("in a linked worktree it returns the main checkout", func(t *testing.T) {
		root := newRepoWithWorktree(t)
		wt := filepath.Join(root, ".worktrees", "feat")

		got, err := gitfiles.MainRoot(wt)
		if err != nil {
			t.Fatal(err)
		}
		if want := resolved(t, root); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("from a subdirectory of a linked worktree it returns the main checkout", func(t *testing.T) {
		root := newRepoWithWorktree(t)
		sub := filepath.Join(root, ".worktrees", "feat", "stack")

		got, err := gitfiles.MainRoot(sub)
		if err != nil {
			t.Fatal(err)
		}
		if want := resolved(t, root); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("in a bare repository's worktree it falls back to the worktree root", func(t *testing.T) {
		src := newRepoWithWorktree(t)
		bare := filepath.Join(t.TempDir(), "repo.git")
		gitExec(t, src, "clone", "--bare", src, bare)
		wt := filepath.Join(t.TempDir(), "wt")
		gitExec(t, bare, "worktree", "add", wt, "-b", "x", "HEAD")

		got, err := gitfiles.MainRoot(wt)
		if err != nil {
			t.Fatal(err)
		}
		if want := resolved(t, wt); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("outside a git repository it returns an error", func(t *testing.T) {
		if _, err := gitfiles.MainRoot(t.TempDir()); err == nil {
			t.Fatal("expected an error, got nil")
		}
	})

	t.Run("a path that does not exist returns an error", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "nope")
		if _, err := gitfiles.MainRoot(missing); err == nil {
			t.Fatal("expected an error, got nil")
		}
		_ = os.Remove(missing)
	})
}
