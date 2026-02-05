<!--
Sync Impact Report (initial creation):
- Version change: (none) → 1.0.0
- New constitution for Roadkit (Linux feature-sync-to-GitHub tool)
- Principles: CLI-First, Git/GitHub as Source of Truth, Local-First Sync, Testability, Configuration as Code, Simplicity
- Templates: plan/spec/tasks reference constitution; no structural changes required.
- Follow-up: None.
-->

# Roadkit Constitution

## Core Principles

### I. CLI-First

All functionality MUST be exposed via a single CLI entrypoint; the tool MUST be scriptable and composable. Text I/O protocol: arguments and stdin for input; stdout for results; stderr for logs and errors. Output MUST support both human-readable and machine-readable (e.g., JSON) formats where it affects automation. Rationale: Linux tooling is used in scripts and CI; composability and parseable output are non-negotiable.

### II. Git/GitHub as Source of Truth

Feature state synced to GitHub MUST map to first-class Git/GitHub concepts: branches, issues, labels, and (when supported) project boards. The tool MUST NOT maintain a separate proprietary feature store that duplicates GitHub data as the canonical state. Rationale: Teams already use GitHub for tracking; the tool extends that workflow rather than replacing it.

### III. Local-First, Sync Explicit

The tool MUST allow defining and inspecting feature state locally (e.g., from `.specify` or project config) without requiring network access. Syncing to GitHub MUST be an explicit user action (e.g., `roadkit sync`); there MUST be no mandatory daemon or background sync. Rationale: Developers work offline and in air-gapped environments; sync-on-demand keeps behavior predictable and avoids surprise pushes.

### IV. Testability

Core logic (feature discovery, mapping, diff calculation) MUST be unit-testable without hitting GitHub. Integration tests for GitHub API usage MUST use a dedicated test repository or mocks; real API calls in tests MUST be opt-in and clearly scoped. Rationale: Reliable CI and refactors depend on fast, deterministic tests.

### V. Configuration as Code

Feature definitions and mapping rules (e.g., which branches/issues correspond to which features) MUST live in the repository as versioned config (e.g., `.roadkit` or under `.specify`), not only in environment or global user config. Rationale: Reproducibility and team alignment; everyone shares the same feature model.

### VI. Simplicity (YAGNI)

Features MUST be added only when justified by user scenarios or spec requirements. Prefer a minimal first release: e.g., sync branches and issues first; project boards, labels, or advanced workflows only when specified. Complexity MUST be documented and justified in plans. Rationale: Keeps the tool maintainable and easy to reason about.

## Additional Constraints

- **Platform**: Primary target is Linux; macOS support is acceptable if it does not compromise Linux behavior. Windows is out of scope unless explicitly specified.
- **Dependencies**: Prefer minimal runtime deps; use system Git and, where applicable, GitHub CLI (`gh`) or official GitHub API with a small, auditable dependency set.
- **Authentication**: GitHub authentication MUST follow standard mechanisms (e.g., `gh auth`, tokens, or Git credential helper); no storage of plaintext passwords in config.

## Development Workflow

- All features MUST have a spec (user scenarios, acceptance criteria) before implementation.
- Constitution Check in plans MUST verify: CLI-First (single entrypoint, scriptable I/O), Git/GitHub as source of truth (no duplicate canonical store), Local-First (no mandatory daemon), Testability (unit + integration strategy), Config as Code (feature config in repo), and Simplicity (no unjustified scope).
- Breaking changes to CLI or config format MUST follow semantic versioning and be documented in a changelog.

## Governance

This constitution supersedes ad-hoc practices for the Roadkit project. All PRs and design docs MUST be checked for compliance with the principles above. Amendments require: (1) documented rationale, (2) update to this file and version bump, (3) propagation to plan/spec/tasks templates and Sync Impact Report. Use this document as the single source of governance for feature and design decisions.

**Version**: 1.0.0 | **Ratified**: 2025-02-05 | **Last Amended**: 2025-02-05
