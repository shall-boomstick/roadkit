# Data Model: GitHub Roadmap Sync

**Feature**: 001-github-roadmap-sync  
**Phase**: 1  
**Date**: 2025-02-05

## Entities

### Feature

A unit of work tracked for the product roadmap. Represented both locally (in specs/config) and on GitHub (issue, optional project card).

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name / title | string | Yes | Short identifier; used in UI and for display |
| status | enum | Yes | e.g. draft, in-progress, done (values configurable or from spec) |
| description | string | No | Longer description or body |
| dates | object | No | e.g. created, updated, target (for roadmap) |
| spec_ref | string | No | Path or ref to speckit spec (e.g. `specs/001-foo/spec.md`) |
| github_issue_id | string | No | GitHub issue number or URL; links local feature to GitHub issue (FR-010) |

**Identity**: Locally, identity is by config/spec path or stable id in config. On GitHub, identity is issue ID (or project card id when project board is used). Uniqueness: one local feature maps to at most one GitHub issue when `github_issue_id` is set.

**Lifecycle**: Created locally or pulled from GitHub. Updated by push (local → GitHub), pull (GitHub → local), or conflict resolution (user chooses). No delete requirement in spec; can be “archived” or closed on GitHub.

---

### Development queue

The local representation of features used for planning and implementation. Not a separate stored entity: it is the collection of features discovered from:

- Versioned config (e.g. `.roadkit.yaml`) listing features and optional `github_issue_id`
- Speckit specs under `specs/` (e.g. one feature per `specs/NNN-short-name/` with metadata from spec or sidecar)

**Relationships**: Contains many Features. Populated by discovery (local) and by pull (from GitHub).

---

### GitHub feature item

The representation of a feature on GitHub. One of:

- **Issue**: GitHub issue with optional label; has title, body, state (open/closed), number.
- **Project card**: Card in a GitHub Project (classic or V2) linked to an issue or standalone.
- **Branch**: Optional; spec allows “branches” as visibility; can be derived from issue or feature branch naming.

**Identity**: Issue number (and repo); project card id when using project board. Used for push (create/update issue), pull (list issues/cards), and conflict detection (same issue changed locally and remotely).

---

### Roadmap

A human-readable, graphical view of features (timeline or board style) generated from feature data. Output is content (HTML or Markdown), not a stored entity; it is published to a configured target (wiki, Pages, or committed file).

| Conceptual field | Description |
|------------------|-------------|
| features | Snapshot of features (local + pulled) used to render |
| style | timeline \| board (configurable) |
| publish_target | wiki \| pages \| file (from config) |

---

### Sync configuration

Stored in versioned config (e.g. `.roadkit.yaml`). Defines how the tool connects and behaves.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| repo | string | Yes | GitHub repo (owner/repo) or full URL |
| auth | reference | Yes | Token or `gh`; no plaintext passwords (FR-006) |
| pull_source | enum | Yes | `label` \| `project` \| `both` (FR-008) |
| pull_label | string | Conditional | Label for issues when pull_source includes label |
| pull_project | string/number | Conditional | Project id or name when pull_source includes project |
| roadmap_publish_target | enum | Yes | `wiki` \| `pages` \| `file` (FR-005) |
| roadmap_file_path | string | Conditional | Path in repo when target is `file` |
| mapping_rules | object | No | What counts as a feature; branch naming; etc. |
| daemon_interval_sec | number | No | Seconds between syncs when daemon runs (optional) |
| rate_limit_max_retries | number | No | Max retries on rate limit (FR-011); default e.g. 3–5 |

**State file (optional)**: Local-only file (e.g. `.roadkit.state.yaml`) can store `github_issue_id` per feature after first push, if not kept in main config.

---

## Relationships

```
Sync configuration 1 ──► 1 repo (GitHub)
Sync configuration 1 ──► N Features (via config + discovery)

Feature N ──► 0..1 GitHub feature item (via github_issue_id)

Development queue = collection(Feature) from local discovery + pull

Roadmap = view(Feature[]) rendered to HTML/Markdown; published to 1 target
```

---

## Validation rules (from spec)

- **FR-008**: `pull_source` must be one of `label`, `project`, `both`; if `label`, `pull_label` required; if `project`, `pull_project` required.
- **FR-010**: On push, if feature has `github_issue_id`, update that issue; else create issue and record new ID in config/state.
- **FR-009**: When both local and GitHub have changes for same feature, do not overwrite; report conflict and prompt user (keep local vs keep GitHub).
- **FR-011**: On rate limit, retry with backoff up to `rate_limit_max_retries` (or default), then fail with clear message.

---

## State transitions (sync)

1. **Push**: For each local feature, if `github_issue_id` set → update issue; else create issue → write back new id.
2. **Pull**: Fetch from GitHub (label and/or project per config); for each item, match to local feature by issue id if present; if both changed → conflict (prompt); else update local from GitHub or add new.
3. **Conflict**: User chooses “keep local” or “keep GitHub”; one side overwrites the other for that feature; sync continues.
