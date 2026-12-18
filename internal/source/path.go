package source

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/abyss/tfwand/internal/gitfiles"
)

// Option configures a Local run.
type Option func(*resolver)

// WithCheckouts maps a repo name to the directory holding its checkout, bypassing
// the sibling lookup for that repo. Use it to point at a dependency that is not
// cloned beside the main checkout, such as one of its linked worktrees.
func WithCheckouts(checkouts map[string]string) Option {
	return func(r *resolver) { r.checkouts = checkouts }
}

// ParseCheckouts parses repeated "<repo>=<path>" values into a map of repo name to
// absolute checkout path. Relative paths resolve against the current directory.
func ParseCheckouts(values []string) (map[string]string, error) {
	out := make(map[string]string, len(values))
	for _, v := range values {
		name, path, ok := strings.Cut(v, "=")
		if !ok || name == "" || path == "" {
			return nil, fmt.Errorf("invalid --checkout %q: want <repo>=<path>", v)
		}
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("invalid --checkout %q: repo %s is given more than once", v, name)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		out[name] = abs
	}
	return out, nil
}

// resolver resolves dependency checkout paths, caching the main worktree root per
// directory so a recursive run shells out to git once per directory rather than
// once per source.
type resolver struct {
	roots     map[string]string
	checkouts map[string]string // repo name -> checkout dir, from --checkout
	used      map[string]bool   // repo names in checkouts that matched a source
}

// newResolver returns a resolver with an initialised cache.
func newResolver(opts ...Option) *resolver {
	r := &resolver{roots: make(map[string]string), used: make(map[string]bool)}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// unusedCheckouts returns an error naming every --checkout repo that no source referenced.
func (r *resolver) unusedCheckouts() error {
	var unused []string
	for name := range r.checkouts {
		if !r.used[name] {
			unused = append(unused, name)
		}
	}
	if len(unused) == 0 {
		return nil
	}
	sort.Strings(unused)
	return fmt.Errorf("--checkout given for repo(s) that no source references: %s", strings.Join(unused, ", "))
}

// checkoutDir returns the dependency checkout for repoName. A --checkout override
// wins. Otherwise the checkout is <parent-of-main-worktree>/<repoName>, so a linked
// worktree of the consuming repo finds the same sibling its main checkout would.
func (r *resolver) checkoutDir(tfDir, repoName string) (string, error) {
	if override, ok := r.checkouts[repoName]; ok {
		r.used[repoName] = true
		resolved, err := filepath.EvalSymlinks(override)
		if err != nil {
			return "", fmt.Errorf("--checkout %s: path not found: %s", repoName, override)
		}
		info, err := os.Stat(resolved)
		if err != nil || !info.IsDir() {
			return "", fmt.Errorf("--checkout %s: not a directory: %s", repoName, override)
		}
		return resolved, nil
	}

	root, ok := r.roots[tfDir]
	if !ok {
		var err error
		root, err = gitfiles.MainRoot(tfDir)
		if err != nil {
			return "", err
		}
		r.roots[tfDir] = root
	}

	checkout := filepath.Join(filepath.Dir(root), repoName)
	info, err := os.Stat(checkout)
	if err != nil {
		return "", fmt.Errorf("sibling checkout not found: %s (clone %s alongside %s, or pass --checkout %s=<path>)", checkout, repoName, root, repoName)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("sibling checkout path is not a directory: %s", checkout)
	}
	return checkout, nil
}

// localPath returns the relative source path to write for a git source found in tfDir.
// It locates the dependency checkout, verifies that directory and the module subpath
// both exist, and derives the path with filepath.Rel.
func (r *resolver) localPath(tfDir, repoName, modulePath string) (string, error) {
	abs, err := filepath.Abs(tfDir)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}

	checkout, err := r.checkoutDir(dir, repoName)
	if err != nil {
		return "", err
	}

	target := filepath.Join(checkout, modulePath)
	tinfo, err := os.Stat(target)
	if err != nil || !tinfo.IsDir() {
		return "", fmt.Errorf("module path not found in sibling checkout: %s", target)
	}

	rel, err := filepath.Rel(dir, target)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}
