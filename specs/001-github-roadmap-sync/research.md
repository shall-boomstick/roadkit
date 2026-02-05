# Research: GitHub Roadmap Sync

**Feature**: 001-github-roadmap-sync  
**Phase**: 0  
**Date**: 2025-02-05

## 1. Language and runtime

**Decision**: Go 1.21+

**Rationale**:
- Single static binary for Linux (and macOS); no runtime install beyond the binary (constitution: minimal deps).
- Strong stdlib for HTTP, JSON, file I/O; small GitHub API client (e.g. `google/go-github`) keeps dependency set auditable.
- CLI and concurrency (e.g. rate-limit backoff, optional daemon) are a good fit for Go.
- Good test support: interfaces allow mocking GitHub client for unit tests without network (constitution: testability).

**Alternatives considered**:
- **Python 3.11 + PyGithub or `gh` CLI**: Faster iteration and `gh` reuse, but requires Python on the host and more moving parts; constitution prefers minimal deps and single-entrypoint CLI.
- **Rust**: Single binary and performance, but longer build and steeper curve for a first version; YAGNI suggests Go for now.

---

## 2. GitHub API usage

**Decision**: Use GitHub REST API via a small, well-maintained client (e.g. `google/go-github`). Prefer REST over GraphQL for simplicity and to match “issues, labels, project” surface from the spec.

**Rationale**:
- REST covers: issues (create/update/list), labels, repo metadata; Projects (classic) and Projects V2 have REST/GraphQL support — use REST where sufficient to avoid two clients.
- Rate-limit handling: client or custom transport with exponential backoff and configurable max retries (FR-011); respect `Retry-After` when present.
- Auth: support `GITHUB_TOKEN` and `gh auth token` (constitution: standard mechanisms); no plaintext passwords in config.

**Alternatives considered**:
- **Shell out to `gh`**: Would reduce code but complicates parsing, error handling, and rate-limit/retry policy; less control for conflict prompt and ID storage.
- **GraphQL only**: More flexible for Projects V2 but adds complexity; can revisit if project-board requirements grow.

---

## 3. Config format and location

**Decision**: YAML config in repo root or under `.specify` (e.g. `.roadkit.yaml` or `.specify/roadkit.yaml`). Schema includes: repo, auth reference, pull source (label / project / both), roadmap publish target (wiki / pages / file), optional daemon interval, and per-feature optional `github_issue_id` (or URL) for push linking.

**Rationale**:
- Versioned in repo satisfies constitution (configuration as code); single file keeps mapping rules and connection details in one place.
- YAML is human-editable and common for CLI tools; optional JSON support can be added later if needed.
- Stored GitHub issue IDs (after first push) live in the same config or a dedicated local-only file (e.g. `.roadkit.state.yaml`) so they are reproducible and optional for VCS.

**Alternatives considered**:
- **JSON only**: Slightly simpler to parse in Go but less friendly for hand-edits.
- **Env-only**: Would not satisfy “config in repo”; env can still override (e.g. `GITHUB_TOKEN`) for secrets.

---

## 4. Daemon and rate limiting

**Decision**: Daemon is an optional subcommand (e.g. `roadkit daemon`) that runs a loop with configurable interval; each cycle runs push/pull as configured. Rate-limit handling: exponential backoff with configurable max retries (e.g. 3–5), then fail with clear error (FR-011). Use GitHub API `X-RateLimit-*` and `Retry-After` when available.

**Rationale**:
- Aligns with constitution: sync is explicit; daemon is optional convenience.
- Backoff avoids hammering the API and satisfies FR-011; clear failure preserves “no silent skip” and “no inconsistent state” (FR-007).

**Alternatives considered**:
- **Fail immediately on rate limit**: Simpler but worse UX for transient limits.
- **Defer to next cycle only**: Could be added as a config option later; not in initial scope.

---

## 5. Graphical roadmap output

**Decision**: Phase 1: generate HTML (or Markdown that renders well on GitHub) for the roadmap view; publish to configurable target (wiki, Pages, or committed file). No heavy image generation in v1; focus on readable, linkable content (timeline or board style) that non-technical stakeholders can open in a browser (SC-004).

**Rationale**:
- Spec requires “graphical, human-readable” and “viewable in a browser”; HTML or GitHub-flavored Markdown meets that and works for wiki, Pages, and committed file.
- Avoids dependency on a headless browser or image lib; keeps scope and deps minimal (YAGNI).

**Alternatives considered**:
- **PNG/SVG export**: Could be a later enhancement; not required for MVP.
- **Third-party roadmap service**: Out of scope; publish target is GitHub-only per spec.
