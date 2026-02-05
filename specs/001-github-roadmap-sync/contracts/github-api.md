# External Interface: GitHub REST API

**Feature**: 001-github-roadmap-sync  
**Phase**: 1  
**Date**: 2025-02-05

## Scope

The tool depends on GitHub REST API (and optionally Projects API) for push, pull, and roadmap publish. This document describes the API surface used and failure/rate-limit behavior.

## Authentication

- **Mechanism**: `Authorization: Bearer <token>` or equivalent (constitution: standard mechanisms; no plaintext passwords in config)
- **Token source**: Environment (`GITHUB_TOKEN`), config reference (e.g. path to token file), or `gh auth token` when available
- **Scopes**: Repo (read/write issues, labels); Projects (if project board used); Contents (if publishing to file in repo); Wiki (if publishing to wiki)

## Endpoints used

### Issues

- **List issues**: `GET /repos/{owner}/{repo}/issues` (labels, state, filter)
- **Create issue**: `POST /repos/{owner}/{repo}/issues` (title, body, labels)
- **Update issue**: `PATCH /repos/{owner}/{repo}/issues/{issue_number}` (title, body, state)
- **Get issue**: `GET /repos/{owner}/{repo}/issues/{issue_number}` (for conflict detection and pull)

### Labels

- **List labels**: `GET /repos/{owner}/{repo}/labels` (for pull filtering by label)

### Projects (when pull_source or visibility uses project)

- **List projects**: Repository or org projects as needed
- **List project cards / items**: To pull features from project board
- **Create/update card**: To push feature to project (if in scope)

### Repository content (when roadmap publish target is file)

- **Create/update file**: `PUT /repos/{owner}/{repo}/contents/{path}` (e.g. `docs/roadmap.md` or `ROADMAP.html`)

### Wiki (when roadmap publish target is wiki)

- **Wiki page create/update**: Wiki API or equivalent for the repo wiki

### GitHub Pages

- **Publish**: Via repo content (e.g. push to `gh-pages` branch or `docs/` for Pages) or Pages API if used

## Rate limiting and retries (FR-011)

- **Headers**: Respect `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`; on 403 with rate limit, respect `Retry-After` when present
- **Behavior**: On 403 (rate limit) or 502/503, retry with exponential backoff; max retries configurable (e.g. 3–5); then fail with clear message to user
- **No silent skip**: Do not proceed with partial sync when rate limited; either succeed after retry or fail clearly (FR-007)

## Error handling

- **401/403**: Auth error; report to user and exit (e.g. exit 2)
- **404**: Repo or resource not found; clear message
- **422**: Validation error (e.g. invalid issue state); report and do not leave state inconsistent
- **5xx**: Retry with backoff up to limit, then fail

## Data mapping

- **Feature → Issue**: title ←→ feature title; body ←→ description; state open/closed ←→ status; issue number stored as `github_issue_id` for linking (FR-010)
- **Conflict detection**: Compare local and remote updated timestamps or content hash; if both changed, prompt user (FR-009)
