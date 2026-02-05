# CLI Contract: roadkit

**Feature**: 001-github-roadmap-sync  
**Phase**: 1  
**Date**: 2025-02-05

## Entrypoint

- **Binary**: `roadkit` (single entrypoint; constitution CLI-First)
- **Protocol**: Arguments and stdin for input; stdout for results; stderr for logs and errors
- **Output formats**: Human-readable (default) and machine-readable (e.g. `--output json` or `-o json`) where automation is affected

## Subcommands

| Command | Description | Exit 0 | Non-zero |
|--------|-------------|--------|----------|
| `roadkit push` | Push local features to GitHub (create/update issues) | All pushed or user resolved conflicts | Auth/config/network error |
| `roadkit pull` | Pull features from GitHub into local queue | All pulled or user resolved conflicts | Auth/config/network error |
| `roadkit sync` | Push then pull (or configurable direction) | Sync completed | Same as push/pull |
| `roadkit roadmap [generate \| publish]` | Generate and/or publish graphical roadmap | Published or written to path | Config/render/publish error |
| `roadkit daemon` | Optional background sync loop | N/A (runs until stop) | Fatal error |
| `roadkit status` or `roadkit list` | List local features and optional GitHub link status | Output to stdout | Config error |

## Global flags (all subcommands)

- `--config <path>`: Override config file path (default: `.roadkit.yaml` or `.specify/roadkit.yaml`)
- `--output json` | `-o json`: Machine-readable output where applicable
- `--dry-run`: For push/pull/sync: report what would be done, do not mutate

## Push / Pull / Sync

- **Stdin**: Not required for normal use; optional for scripting (e.g. pipe list of feature ids)
- **Stdout**: Summary of actions (created N, updated M, conflicts K); with `-o json`: structured object (e.g. `{ "created": [], "updated": [], "conflicts": [] }`)
- **Stderr**: Progress, warnings, rate-limit retries
- **Conflict resolution**: When conflicts exist, prompt on stderr/tty and read choice from stdin or interactive tty (keep local / keep GitHub); non-interactive: exit non-zero and list conflicts in stdout/json

## Roadmap

- `roadkit roadmap generate`: Write rendered roadmap to stdout or `--out <path>`
- `roadkit roadmap publish`: Generate and publish to configured target (wiki / Pages / file)
- Output format (HTML or Markdown) is implementation detail; viewable in browser (SC-004)

## Daemon

- `roadkit daemon`: Read config for `daemon_interval_sec`; loop push/pull (or sync) at interval; on rate limit apply backoff (FR-011); on fatal error exit non-zero
- No stdin required; stderr for logs

## Exit codes

- `0`: Success
- `1`: Usage / config error
- `2`: Auth error (e.g. token missing or invalid)
- `3`: Network or GitHub API error (after retries)
- `4`: Conflicts present and non-interactive (user must resolve)

## Config location

- Default: `.roadkit.yaml` or `.specify/roadkit.yaml` in repo root (constitution: config as code)
- Override: `--config <path>`
