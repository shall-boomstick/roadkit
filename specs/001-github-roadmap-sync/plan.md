# Implementation Plan: GitHub Roadmap Sync

**Branch**: `001-github-roadmap-sync` | **Date**: 2025-02-05 | **Spec**: [spec.md](./spec.md)  
**Input**: Feature specification from `specs/001-github-roadmap-sync/spec.md`

## Summary

Build a Linux CLI (with optional daemon) that syncs feature definitions between the local speckit/spec workflow and GitHub. Users can push local features to GitHub (as issues, with optional project board), pull features from GitHub (from configurable sources: label, project board, or both), resolve conflicts via prompt, and generate a graphical roadmap publishable to wiki, Pages, or a committed file. Core: single CLI entrypoint, config-as-code (`.roadkit` or under `.specify`), GitHub as source of truth for remote state, explicit sync (no mandatory daemon), rate-limit retry with backoff.

## Technical Context

**Language/Version**: Go 1.21+ (see [research.md](./research.md))  
**Primary Dependencies**: GitHub REST API client (small, auditable), config parser (YAML or JSON), system Git for repo detection  
**Storage**: Files only — versioned config in repo (e.g. `.roadkit` or `specs/.roadkit-config`), optional local state file for stored GitHub issue IDs  
**Testing**: `go test`; unit tests for feature discovery, mapping, diff; integration tests with GitHub API mocks or dedicated test repo  
**Target Platform**: Linux (primary), macOS acceptable; Windows out of scope  
**Project Type**: Single project (CLI)  
**Performance Goals**: Push/pull sync for typical repo (tens to low hundreds of features) completes within 1 minute (SC-001)  
**Constraints**: Offline-capable for config and feature inspection; no mandatory daemon; standard GitHub auth (token / `gh auth`); rate-limit retry with backoff (FR-011)  
**Scale/Scope**: Hundreds of features per repo; single repo per run

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|--------|
| I. CLI-First | Pass | Single CLI entrypoint; scriptable; stdout/stderr; JSON option for automation |
| II. Git/GitHub as Source of Truth | Pass | Features map to GitHub issues (and optionally project); no duplicate canonical store |
| III. Local-First, Sync Explicit | Pass | Config and feature list work offline; sync only on user command; daemon optional |
| IV. Testability | Pass | Unit tests for discovery/mapping/diff; integration tests with mocks or test repo |
| V. Configuration as Code | Pass | Feature definitions and mapping in repo config (`.roadkit` or under `.specify`) |
| VI. Simplicity (YAGNI) | Pass | Scope from spec; issues + optional project; roadmap publish targets configurable |
| Additional: Auth, Dependencies | Pass | Standard GitHub auth; minimal deps (GitHub API client, config) |

No violations. Complexity table omitted.

## Project Structure

### Documentation (this feature)

```text
specs/001-github-roadmap-sync/
├── plan.md              # This file
├── research.md          # Phase 0
├── data-model.md        # Phase 1
├── quickstart.md        # Phase 1
├── contracts/           # Phase 1 (CLI + external interfaces)
└── tasks.md             # Phase 2 (/speckit.tasks)
```

### Source Code (repository root)

```text
src/
├── models/              # Feature, Config, SyncState
├── services/            # GitHub client, sync (push/pull), conflict resolution, roadmap render
├── cli/                 # Commands: push, pull, sync, roadmap publish, daemon (optional)
└── lib/                 # Config load, feature discovery from specs, mapping

tests/
├── contract/            # CLI output contracts if needed
├── integration/         # GitHub API (mocked or test repo)
└── unit/                # Discovery, mapping, diff, conflict detection
```

**Structure Decision**: Single-project CLI. All behavior behind one binary; `cli/` dispatches subcommands; `services/` contains GitHub and sync logic; `lib/` is used by both CLI and services for config and feature discovery. Tests separate unit (no network) from integration (GitHub).

## Complexity Tracking

Not applicable — no constitution violations.
