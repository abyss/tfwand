# tfwand

`wand` is an OpenTofu/Terraform utility toolkit. It provides commands for pinning module versions across your codebase, swapping module sources to local checkouts for development, and running plan/apply operations across multiple directories.

## Installation

```bash
brew install abyss/tools/tfwand
```

Or build from source:

```bash
go install github.com/abyss/tfwand@latest
```

## Usage

### Pin module versions

Update a specific module path to a new version:

```bash
wand pin module network v2.1.0
wand pin module aws/vpc v1.3.0
```

Update all references to a repository regardless of subdirectory:

```bash
wand pin repo my-modules v3.0.0
```

### Swap sources for local development

Swap pinned git sources for local relative paths, to test an uncommitted change in a dependency repo without pushing a tag (`src` is an alias for `source`):

```bash
wand source local              # rewrite every pinned git source in scope
wand source remote             # restore the original git ref
wand source status             # list active swaps
wand source status --check     # exit nonzero if any swap is active
```

`local` comments out each matched line and adds one pointing at a sibling checkout of that repo, which has to exist alongside your repo's main checkout (see [Git worktrees](#git-worktrees)):

```hcl
# source = "git@github.com:org/some-repo.git//modules/vpc?ref=v1.2.0"
source = "../some-repo/modules/vpc"
```

Scope is recursive from the current directory, skipping `.terraform` and nested git trees (linked worktrees and submodules below the current directory). Run `wand` inside a worktree to act on that worktree only. Use `--dir <path>` on any subcommand to narrow it to one directory, without recursion.

Sources with no `//path` resolve to the repo directory itself, and the `ssh://`, `https://` and `git::` forms all work. `local` validates every source before writing anything. `remote` only removes a local-path line it can positively identify, so it reports a hand-edited block instead of deleting it. Both directions are idempotent, which makes `remote` safe to run before every commit and `--check` usable as a pre-commit hook. `--check` also fails on a block that can no longer be verified.

`remote` restores the ref verbatim and knows nothing of newer tags, so bump afterwards:

```bash
wand source remote
wand pin repo some-repo v1.3.0
```

#### Git worktrees

`wand source local` finds a dependency in the directory next to the **main checkout** of your repo, not next to the directory you run it in. Inside a linked worktree, `wand` asks git for the main checkout (`git worktree list`), so the lookup is the same wherever the worktree lives:

```text
~/Code/
├── my-stacks/                  main checkout
│   └── .worktrees/feat/        linked worktree: run wand here
└── some-repo/                  dependency, found next to my-stacks
```

```bash
cd ~/Code/my-stacks/.worktrees/feat
wand source local               # for a .tf file at the worktree root: source = "../../../some-repo/modules/vpc"
```

If the repo is bare, there is no main checkout, so `wand` looks next to the current worktree instead.

To point a source at a dependency checkout that is not next to the main checkout, such as one of the dependency's own worktrees, pass `--checkout <repo>=<path>`. `<repo>` is the repo name in the source URL (`some-repo` for `git@github.com:org/some-repo.git`). `<path>` is the checkout root, absolute or relative to the current directory. The module subpath from the source is appended to it.

```bash
wand source local --checkout some-repo=../some-repo/.worktrees/feat-x
wand source local --checkout some-repo="$HOME/Code/some-repo-feat-x" --checkout other-repo=../other-repo
```

Rules for `--checkout`:

- It is repeatable, one flag per repo.
- It wins over the sibling lookup for that repo. Repos without an override still use the sibling lookup.
- Every `--checkout` repo must match at least one source in scope. A name that matches nothing, such as a typo, fails the run and writes nothing.
- It applies to `local` only. `remote` restores the original git ref and needs no path.

Recursive runs skip nested worktrees. From a main checkout, `wand` does not touch files in `.worktrees/` or `.claude/worktrees/`. Run `wand` inside a worktree to act on that worktree.

### Plan

Summarise `tf plan` output across multiple directories:

```bash
wand plan all          # all directories containing .tf files
wand plan git          # directories with git changes
wand plan staged       # directories with staged git changes
wand plan dir ./prod   # a single directory
```

Use `--exclude` to skip directories matching a prefix (repeatable):

```bash
wand plan all --exclude prod
wand plan all --exclude prod --exclude staging/legacy
```

### Apply

Run `tf init` + `tf apply` across multiple directories:

```bash
wand apply all         # all directories containing .tf files
wand apply git         # directories with git changes
wand apply staged      # directories with staged git changes
wand apply dir ./prod  # a single directory
```

Use `--exclude` to skip directories matching a prefix (repeatable):

```bash
wand apply all --exclude prod
wand apply git --exclude prod --exclude staging/legacy
```

### Upgrade

Run `tf init -upgrade` across multiple directories. A failure in one directory does not stop the rest; failed directories are listed at the end and the command exits nonzero:

```bash
wand upgrade all         # all directories containing .tf files
wand upgrade git         # directories with git changes
wand upgrade staged      # directories with staged git changes
wand upgrade dir ./prod  # a single directory
```

`--exclude` works the same as for `apply`.

### Options

The `tf` binary defaults to `tf`. Override with a flag or environment variable:

```bash
wand --tf tofu plan all
WAND_TF_BIN=terraform wand plan all
```
