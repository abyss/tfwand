package tffiles_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/abyss/tfwand/internal/tffiles"
)

const (
	worktreeGitdir  = "gitdir: /repo/.git/worktrees/feat\n"
	submoduleGitdir = "gitdir: ../../.git/modules/mods\n"
)

// markTree creates dir with a .git file holding content.
func markTree(t *testing.T, dir, content string) {
	t.Helper()
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(filepath.Join(dir, ".git"), []byte(content), 0o644))
}

func TestIsLinkedWorktree(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    bool
	}{
		{"linked worktree gitdir", worktreeGitdir, true},
		{"relative worktree gitdir", "gitdir: ../.git/worktrees/feat\n", true},
		{"worktree of a submodule", "gitdir: /repo/.git/modules/mods/worktrees/feat\n", true},
		{"windows separators", "gitdir: C:\\repo\\.git\\worktrees\\feat\n", true},
		{"submodule gitdir", submoduleGitdir, false},
		{"no gitdir prefix", "something else\n", false},
		{"empty file", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			markTree(t, dir, tc.content)
			if got := tffiles.IsLinkedWorktree(dir); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("a .git directory is not a linked worktree", func(t *testing.T) {
		dir := t.TempDir()
		must(t, os.Mkdir(filepath.Join(dir, ".git"), 0o755))
		if tffiles.IsLinkedWorktree(dir) {
			t.Error("expected false")
		}
	})

	t.Run("a directory without .git is not a linked worktree", func(t *testing.T) {
		if tffiles.IsLinkedWorktree(t.TempDir()) {
			t.Error("expected false")
		}
	})
}

func TestWalkSkipsLinkedWorktrees(t *testing.T) {
	t.Run("files in linked worktrees are skipped", func(t *testing.T) {
		root := t.TempDir()
		touch(t, root, "main.tf")
		wt := filepath.Join(root, ".worktrees", "feat")
		markTree(t, wt, worktreeGitdir)
		touch(t, wt, "main.tf")
		wt2 := filepath.Join(root, ".claude", "worktrees", "feat2")
		markTree(t, wt2, worktreeGitdir)
		stack := filepath.Join(wt2, "stack")
		must(t, os.MkdirAll(stack, 0o755))
		touch(t, stack, "main.tf")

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

	t.Run("the walk root is walked even when it is a linked worktree", func(t *testing.T) {
		root := t.TempDir()
		markTree(t, root, worktreeGitdir)
		touch(t, root, "main.tf")

		got, err := tffiles.Files(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Errorf("expected 1 file, got %v", got)
		}
	})

	t.Run("submodules are walked", func(t *testing.T) {
		root := t.TempDir()
		sub := filepath.Join(root, "vendor", "mods")
		markTree(t, sub, submoduleGitdir)
		touch(t, sub, "main.tf")

		got, err := tffiles.Files(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Errorf("expected 1 file, got %v", got)
		}
	})

	t.Run("a nested clone with a .git directory is walked", func(t *testing.T) {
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
