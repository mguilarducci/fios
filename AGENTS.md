# AGENTS.md

## Agent skills

### Issue tracker

Issues and specs are tracked in GitHub Issues (`mguilarducci/fios`) via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root, created lazily. See `docs/agents/domain.md`.

## Code layout

Before adding, moving or splitting Go code under `internal/`, read `docs/adr/0001-packages-own-their-layers.md`: it defines what a package is, which files it grows, how a big file splits, and why domain types carry no serialization.
