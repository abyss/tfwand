package source

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func mkdirs(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// worktreeLayout builds <parent>/my-stacks (a git repo with one commit and a linked
// worktree at .worktrees/feat) beside <parent>/some-repo/modules/vpc. It returns the
// symlink-resolved parent and the worktree's stack directory.
func worktreeLayout(t *testing.T) (parent, wtStack string) {
	t.Helper()
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	parent = tmp

	consumer := mkdirs(t, filepath.Join(parent, "my-stacks"))
	initGitConsumerRepo(t, consumer)
	if err := os.WriteFile(filepath.Join(consumer, "README.md"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, consumer, "add", "README.md")
	gitIn(t, consumer, "commit", "-m", "init")
	gitIn(t, consumer, "worktree", "add", filepath.Join(".worktrees", "feat"), "-b", "feat")

	mkdirs(t, filepath.Join(parent, "some-repo", "modules", "vpc"))
	wtStack = mkdirs(t, filepath.Join(consumer, ".worktrees", "feat", "stack"))
	return parent, wtStack
}

func TestLocalPathInWorktree(t *testing.T) {
	t.Run("a linked worktree resolves the sibling of the main checkout", func(t *testing.T) {
		parent, wtStack := worktreeLayout(t)

		got, err := newResolver().localPath(wtStack, "some-repo", "modules/vpc")
		if err != nil {
			t.Fatal(err)
		}
		want, err := filepath.Rel(wtStack, filepath.Join(parent, "some-repo", "modules", "vpc"))
		if err != nil {
			t.Fatal(err)
		}
		if got != filepath.ToSlash(want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("a --checkout override wins over the sibling lookup", func(t *testing.T) {
		parent, wtStack := worktreeLayout(t)
		depTree := mkdirs(t, filepath.Join(parent, "some-repo-feat-x", "modules", "vpc"))
		depRoot := filepath.Dir(filepath.Dir(depTree))

		r := newResolver(WithCheckouts(map[string]string{"some-repo": depRoot}))
		got, err := r.localPath(wtStack, "some-repo", "modules/vpc")
		if err != nil {
			t.Fatal(err)
		}
		want, err := filepath.Rel(wtStack, depTree)
		if err != nil {
			t.Fatal(err)
		}
		if got != filepath.ToSlash(want) {
			t.Errorf("got %q, want %q", got, want)
		}
		if !r.used["some-repo"] {
			t.Error("override was not recorded as used")
		}
	})

	t.Run("an override applies only to the named repo", func(t *testing.T) {
		parent, wtStack := worktreeLayout(t)
		other := mkdirs(t, filepath.Join(parent, "other-checkout"))

		r := newResolver(WithCheckouts(map[string]string{"another-repo": other}))
		if _, err := r.localPath(wtStack, "some-repo", "modules/vpc"); err != nil {
			t.Fatal(err)
		}
		if r.used["another-repo"] {
			t.Error("override for another-repo was marked used")
		}
	})

	t.Run("an override path that does not exist returns an error naming it", func(t *testing.T) {
		parent, wtStack := worktreeLayout(t)
		missing := filepath.Join(parent, "nope")

		r := newResolver(WithCheckouts(map[string]string{"some-repo": missing}))
		_, err := r.localPath(wtStack, "some-repo", "modules/vpc")
		if err == nil || !strings.Contains(err.Error(), "--checkout some-repo: path not found") {
			t.Fatalf("got %v, want a path not found error", err)
		}
	})

	t.Run("an override path that is a file returns an error", func(t *testing.T) {
		parent, wtStack := worktreeLayout(t)
		file := filepath.Join(parent, "a-file")
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}

		r := newResolver(WithCheckouts(map[string]string{"some-repo": file}))
		_, err := r.localPath(wtStack, "some-repo", "modules/vpc")
		if err == nil || !strings.Contains(err.Error(), "not a directory") {
			t.Fatalf("got %v, want a not a directory error", err)
		}
	})

	t.Run("a missing sibling error suggests --checkout", func(t *testing.T) {
		_, wtStack := worktreeLayout(t)

		_, err := newResolver().localPath(wtStack, "absent-repo", "modules/vpc")
		if err == nil || !strings.Contains(err.Error(), "--checkout absent-repo=<path>") {
			t.Fatalf("got %v, want a hint naming --checkout", err)
		}
	})
}

func TestLocalWithCheckouts(t *testing.T) {
	t.Run("a swap written from a worktree points at the override", func(t *testing.T) {
		parent, wtStack := worktreeLayout(t)
		depRoot := filepath.Join(parent, "some-repo-feat-x")
		mkdirs(t, filepath.Join(depRoot, "modules", "vpc"))
		file := filepath.Join(wtStack, "main.tf")
		original := "source = \"git@github.com:org/some-repo.git//modules/vpc?ref=v1.2.0\"\n"
		if err := os.WriteFile(file, []byte(original), 0o644); err != nil {
			t.Fatal(err)
		}

		if err := Local([]string{file}, WithCheckouts(map[string]string{"some-repo": depRoot})); err != nil {
			t.Fatal(err)
		}

		got, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		want := "# source = \"git@github.com:org/some-repo.git//modules/vpc?ref=v1.2.0\"\n" +
			"source = \"../../../../some-repo-feat-x/modules/vpc\"\n"
		if string(got) != want {
			t.Errorf("\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("an override that matches no source fails and writes nothing", func(t *testing.T) {
		parent, wtStack := worktreeLayout(t)
		unused := mkdirs(t, filepath.Join(parent, "unused"))
		file := filepath.Join(wtStack, "main.tf")
		original := "source = \"git@github.com:org/some-repo.git//modules/vpc?ref=v1.2.0\"\n"
		if err := os.WriteFile(file, []byte(original), 0o644); err != nil {
			t.Fatal(err)
		}

		err := Local([]string{file}, WithCheckouts(map[string]string{"typo-repo": unused}))
		if err == nil || !strings.Contains(err.Error(), "typo-repo") {
			t.Fatalf("got %v, want an error naming typo-repo", err)
		}
		got, readErr := os.ReadFile(file)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if string(got) != original {
			t.Errorf("file was modified:\n%s", got)
		}
	})
}

func TestParseCheckouts(t *testing.T) {
	t.Run("parses repo=path pairs into absolute paths", func(t *testing.T) {
		got, err := ParseCheckouts([]string{"a=/abs/a", "b=rel/b"})
		if err != nil {
			t.Fatal(err)
		}
		if got["a"] != "/abs/a" {
			t.Errorf("a = %q", got["a"])
		}
		if !filepath.IsAbs(got["b"]) || !strings.HasSuffix(got["b"], filepath.Join("rel", "b")) {
			t.Errorf("b = %q, want an absolute path ending in rel/b", got["b"])
		}
	})

	t.Run("no values returns an empty map", func(t *testing.T) {
		got, err := ParseCheckouts(nil)
		if err != nil || len(got) != 0 {
			t.Errorf("got %v, %v", got, err)
		}
	})

	for name, value := range map[string]string{
		"no equals sign": "some-repo",
		"empty repo":     "=/path",
		"empty path":     "some-repo=",
	} {
		t.Run(name+" is rejected", func(t *testing.T) {
			if _, err := ParseCheckouts([]string{value}); err == nil {
				t.Fatalf("expected an error for %q", value)
			}
		})
	}

	t.Run("a repo given twice is rejected", func(t *testing.T) {
		if _, err := ParseCheckouts([]string{"a=/x", "a=/y"}); err == nil {
			t.Fatal("expected an error")
		}
	})
}
