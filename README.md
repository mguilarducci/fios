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

The tests need Docker running: `mise run test` (and so `mise run check` and
the pre-push hook) first runs `mise run db`, which starts the local Postgres
from `compose.yaml` (see AGENTS.md). Stop it with `docker compose down`; add
`--volumes` to also delete its data.

### Git hooks

[lefthook](https://lefthook.dev) runs these checks, configured in `lefthook.yml`:

| Hook       | Command                                   | What it checks                                                                   |
| ---------- | ----------------------------------------- | -------------------------------------------------------------------------------- |
| pre-commit | `mise run fmt:staged <staged .go files>`  | Formats staged Go files and adds the fixes                                       |
| pre-commit | `mise run lint:gomod`                     | `go.mod`/`go.sum` are tidy (only when one is staged)                             |
| pre-commit | `mise run lint:secrets staged`            | Secrets in the staged changes                                                    |
| pre-push   | `mise run lint:secrets range <push-url>`  | Secrets in the commits being pushed                                              |
| pre-push   | `mise run --at <pushed tip> check`        | Lints, vulnerability scan and tests, with the pushed tip's own tasks (see below) |
| pre-push   | `mise run --at <pushed tip> lint:actions` | GitHub Actions files (only when the push changes them)                           |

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

The pre-push hook checks the commits being pushed, not the working tree: it
runs `check` and `lint:actions` on each pushed branch or tag tip in a
temporary worktree.
In the hook, `check` leaves out `lint:secrets` and `lint:actions`, which the
other pre-push jobs run on the pushed commits only. Run `mise run check`
yourself to check the working tree before pushing. A pushed tip from before
these hooks (a lower branch of a stack, an old tag) has no `check` task, so
the hook skips it and says so.

Checking a pushed tip runs that commit's own mise tasks and tests, with no
trust prompt (mise trusts it because the main checkout is trusted), even for
a branch you never checked out. Before pushing someone else's commits that
you haven't read, skip those jobs: `LEFTHOOK_EXCLUDE=check,actions git push ...`.

`mise run lint` runs every read-only lint. `lint:generate` runs `go generate
./...` on a temporary copy of the tree and fails when that changes any file.
`lint:sqlc` runs `go tool sqlc diff`, which fails when the committed sqlc code
does not match what `mise run generate:sqlc` would write.
`mise run lint:vuln` (govulncheck)
needs the network, so only `mise run check` runs it, with `lint` and
`mise run test`.

The hooks fail when lefthook cannot be found, so a broken setup never skips
them silently. Git clients that don't load mise into `PATH` hit this too: run
`mise install` and commit from a shell where mise is active.

### Skipping hooks

- Skip some commands: `LEFTHOOK_EXCLUDE=secrets git commit ...`
  (comma-separated command or script names from `lefthook.yml`).
- When `lint:vuln` can't reach the vulnerability database, the push fails;
  `LEFTHOOK_EXCLUDE=check git push ...` skips the whole pre-push `check`.
- Without Docker running, the push fails at `db`: start Docker, or skip the
  check with `LEFTHOOK_EXCLUDE=check git push ...`.
- Skip a whole hook: `git commit --no-verify` or `git push --no-verify`.
- Personal, permanent tweaks go in `lefthook-local.yml`, which git ignores.

A secret committed with `--no-verify` is still caught by the pre-push scan.
