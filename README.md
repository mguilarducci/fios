# fios

## Development

### Setup

Install [mise](https://mise.jdx.dev), then run from the repo root:

```sh
mise install
```

This installs the pinned tools (Go, linters, lefthook, gitleaks) and the git
hooks. `lefthook install` runs after every `mise install`, so running it again
repairs the hooks.

### Git hooks

[lefthook](https://lefthook.dev) runs these checks, configured in `lefthook.yml`:

| Hook       | Command                                  | What it checks                                       |
| ---------- | ---------------------------------------- | ---------------------------------------------------- |
| pre-commit | `mise run fmt:staged <staged .go files>` | Formats staged Go files and adds the fixes           |
| pre-commit | `mise run lint:gomod`                    | `go.mod`/`go.sum` are tidy (only when one is staged) |
| pre-commit | `mise run lint:secrets staged`           | Secrets in the staged changes                        |
| pre-push   | `mise run lint:secrets range <push-url>` | Secrets in the commits being pushed                  |

The secret scan uses [gitleaks](https://github.com/gitleaks/gitleaks) with
`.gitleaks.toml`. Run `mise run lint:secrets` to scan the full history.
Every history scan includes the changes made in merge commits.
The pre-push scan asks the server it pushes to which branches and tags it
has, and scans every pushed commit that they don't reach.

`mise run fmt` formats the whole tree, or only the files passed to it.
`mise run lint:fmt` only reports formatting issues and never rewrites files.
The pre-commit hook never rewrites a partially staged Go file (one that also
has unstaged changes). It only checks the staged version, and if that is not
formatted the commit fails and leaves the file as it was: run
`mise run fmt <file>`, stage only the formatting changes with
`git add -p <file>` (so your unstaged changes stay out of the commit), and
commit again.

The hooks fail when lefthook cannot be found, so a broken setup never skips
them silently. Git clients that don't load mise into `PATH` hit this too: run
`mise install` and commit from a shell where mise is active.

### Skipping hooks

- Skip some commands: `LEFTHOOK_EXCLUDE=secrets git commit ...`
  (comma-separated command or script names from `lefthook.yml`).
- Skip a whole hook: `git commit --no-verify` or `git push --no-verify`.
- Personal, permanent tweaks go in `lefthook-local.yml`, which git ignores.

A secret committed with `--no-verify` is still caught by the pre-push scan.
