# Quickstart: GitHub Roadmap Sync

**Feature**: 001-github-roadmap-sync  
**Phase**: 1  
**Date**: 2025-02-05

## Purpose

Get a developer from zero to a working push/pull sync and roadmap publish for this feature. Assumes repo has speckit specs (e.g. `specs/NNN-name/spec.md`) and will add Roadkit config.

## Prerequisites

- Go 1.21+ (see [plan](./plan.md) and [research](./research.md))
- Git repo with GitHub remote
- GitHub token with repo (and optional Projects) scope, or `gh auth login` already done

## 1. Config

Create `.roadkit.yaml` (or `.specify/roadkit.yaml`) in repo root:

```yaml
repo: "owner/repo"           # or full GitHub URL
# auth: use GITHUB_TOKEN env or gh auth

pull_source: both             # label | project | both
pull_label: feature           # when using label
pull_project: 1               # project id when using project

roadmap_publish_target: file  # wiki | pages | file
roadmap_file_path: docs/ROADMAP.md

rate_limit_max_retries: 5
```

Do not commit secrets; use env or `gh` for auth.

## 2. Feature discovery (local)

Local features are discovered from:

- **Config**: Optional `features` list in `.roadkit.yaml` with `name`, `status`, optional `github_issue_id`
- **Specs**: Each `specs/NNN-short-name/` with a `spec.md` can be treated as one feature; optional sidecar or frontmatter for `github_issue_id`

After first push, the tool records created issue numbers in config or `.roadkit.state.yaml` (FR-010).

## 3. First push

```bash
export GITHUB_TOKEN="..."   # or rely on gh auth
roadkit push
```

- Creates GitHub issues for local features that have no `github_issue_id`
- Updates existing issues where `github_issue_id` is set
- Writes back new issue IDs so next push updates instead of creating

Use `--dry-run` to see planned actions without mutating.

## 4. First pull

```bash
roadkit pull
```

- Fetches issues (and optionally project cards) per `pull_source`
- Adds or updates local queue; on conflict, prompts (keep local vs keep GitHub) (FR-009)

## 5. Roadmap

```bash
roadkit roadmap publish
```

- Generates roadmap from current feature set (local + pulled)
- Publishes to configured target (wiki, Pages, or file); for file, commits or writes to `roadmap_file_path`

## 6. Optional daemon

```bash
roadkit daemon
```

- Runs push/pull (or sync) every `daemon_interval_sec` seconds
- On rate limit: retry with backoff (FR-011); then exit with clear error if max retries exceeded

## Key files

| Path | Purpose |
|------|---------|
| `.roadkit.yaml` or `.specify/roadkit.yaml` | Config (repo, pull source, roadmap target, options) |
| `.roadkit.state.yaml` (optional) | Stored GitHub issue IDs after first push |
| `specs/NNN-name/spec.md` | Speckit feature specs; discovered as local features |

## Contracts and design

- [CLI contract](./contracts/cli.md): subcommands, flags, exit codes
- [GitHub API usage](./contracts/github-api.md): endpoints, rate limit, errors
- [Data model](./data-model.md): entities and relationships

## Next steps

- Run `/speckit.tasks` to break the plan into implementation tasks
- Implement in order: config load → feature discovery → GitHub client → push → pull → conflict prompt → roadmap generate/publish → daemon (optional)

## Validation (T028)

- **Config discovery**: Default paths `.roadkit.yaml`, `.specify/roadkit.yaml`; override with `--config`.
- **Commands**: `roadkit push`, `roadkit pull`, `roadkit sync`, `roadkit roadmap generate`, `roadkit roadmap publish`, `roadkit daemon`, `roadkit status` (or `roadkit list`).
- **Roadmap publish**: Target `file` writes to `roadmap_file_path` (default `docs/ROADMAP.html`); targets `wiki` and `pages` return a clear "not yet implemented" error.
- **Exit codes**: 0 success, 1 config/usage, 2 auth, 3 network, 4 conflicts (non-interactive).
