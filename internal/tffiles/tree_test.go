package tffiles_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/abyss/tfwand/internal/tffiles"
)

// markTree makes dir look like a linked worktree or submodule root: a .git file.
func markTree(t *testing.T, dir string) {
	t.Helper()
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: /elsewhere/.git/worktrees/x\n"), 0o644))
}

func TestIsNestedTree(t *testing.T) {
	t.Run("directory with a .git file is a nested tree", func(t *testing.T) {
		dir := t.TempDir()
		markTree(t, dir)
		if !tffiles.IsNestedTree(dir) {
			t.Error("expected true")
		}
	})

	t.Run("directory with a .git directory is not", func(t *testing.T) {
		dir := t.TempDir()
		must(t, os.Mkdir(filepath.Join(dir, ".git"), 0o755))
		if tffiles.IsNestedTree(dir) {
			t.Error("expected false")
		}
	})

	t.Run("directory without .git is not", func(t *testing.T) {
		if tffiles.IsNestedTree(t.TempDir()) {
			t.Error("expected false")
		}
	})
}

func TestWalkSkipsNestedTrees(t *testing.T) {
	t.Run("files in a nested worktree are skipped", func(t *testing.T) {
		root := t.TempDir()
		touch(t, root, "main.tf")
		wt := filepath.Join(root, ".worktrees", "feat")
		markTree(t, wt)
		touch(t, wt, "main.tf")
		claude := filepath.Join(root, ".claude", "worktrees", "feat2", "stack")
		markTree(t, filepath.Dir(claude))
		must(t, os.MkdirAll(claude, 0o755))
		touch(t, claude, "main.tf")

		got, err := tffiles.Files(root)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(root, "main.tf")
		if len(got) != 1 || got[0] != want {
			t.Errorf("expected [%s], got %v", want, got)
		}

		dirs, err := tffiles.FindDirs(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(dirs) != 1 || dirs[0] != root {
			t.Errorf("expected [%s], got %v", root, dirs)
		}
	})

	t.Run("the walk root is walked even when it is a worktree", func(t *testing.T) {
		root := t.TempDir()
		markTree(t, root)
		touch(t, root, "main.tf")

		got, err := tffiles.Files(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Errorf("expected 1 file, got %v", got)
		}
	})

	t.Run("a nested clone with a .git directory is still walked", func(t *testing.T) {
		root := t.TempDir()
		clone := filepath.Join(root, "vendor", "clone")
		must(t, os.MkdirAll(filepath.Join(clone, ".git"), 0o755))
		touch(t, clone, "main.tf")

		got, err := tffiles.Files(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Errorf("expected 1 file, got %v", got)
		}
	})
}
