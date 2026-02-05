# Tasks: GitHub Roadmap Sync

**Input**: Design documents from `specs/001-github-roadmap-sync/`  
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Not explicitly requested in spec; implementation tasks only.

**Organization**: Tasks grouped by user story for independent implementation and testing.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: User story (US1, US2, US3, US4) for phase tasks only
- Include exact file paths in descriptions

## Path Conventions

- Single project: `src/`, `tests/` at repository root (per plan.md)
- Go 1.21+; paths under `src/models/`, `src/services/`, `src/cli/`, `src/lib/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and structure per plan

- [x] T001 Create project structure per plan: `src/models/`, `src/services/`, `src/cli/`, `src/lib/`, `tests/unit/`, `tests/integration/`, `tests/contract/`
- [x] T002 Initialize Go module at repo root (`go mod init`) and add dependencies: GitHub API client (e.g. `google/go-github`), YAML parser (e.g. `gopkg.in/yaml.v3`)
- [x] T003 [P] Add lint/format config (e.g. `golangci-lint`) and Makefile or scripts for `build` and `test` at repo root

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Config, models, discovery, GitHub client, and CLI root. MUST be complete before any user story.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [x] T004 Implement config load in `src/lib/config.go`: read `.roadkit.yaml` or `.specify/roadkit.yaml`, parse repo, pull_source, pull_label, pull_project, roadmap_publish_target, roadmap_file_path, rate_limit_max_retries, daemon_interval_sec (data-model Sync configuration)
- [x] T005 [P] Create Feature model in `src/models/feature.go`: title, status, description, spec_ref, github_issue_id (per data-model.md)
- [x] T006 [P] Create Config model in `src/models/config.go`: Sync configuration fields (repo, auth ref, pull_source, pull_label, pull_project, roadmap_publish_target, roadmap_file_path, daemon_interval_sec, rate_limit_max_retries)
- [x] T007 Implement feature discovery in `src/lib/discovery.go`: scan `specs/NNN-*/`, read spec metadata or sidecar for feature title/status and optional github_issue_id; merge with config feature list
- [x] T008 Implement GitHub API client in `src/services/github.go`: auth via GITHUB_TOKEN or gh, issues create/update/list; rate-limit retry with exponential backoff and configurable max retries (FR-011); respect Retry-After
- [x] T009 Implement CLI root in `src/cli/root.go`: binary entrypoint, global flags `--config`, `--output json`, `--dry-run`; subcommand dispatch (push, pull, sync, roadmap, daemon, status)

**Checkpoint**: Foundation ready — user story implementation can begin

---

## Phase 3: User Story 1 - Push Local Features to GitHub (Priority: P1) 🎯 MVP

**Goal**: Push local features to GitHub as issues; create new issues or update existing by github_issue_id; record new IDs after first push.

**Independent Test**: Define a few local features (in config or specs), run `roadkit push`, verify issues exist in GitHub and new issue IDs are stored; run push again and verify updates.

### Implementation for User Story 1

- [x] T010 [US1] Implement push command in `src/cli/push.go`: load config, run discovery, call push service, output summary (created/updated counts); support --dry-run
- [x] T011 [US1] Implement push service in `src/services/push.go`: for each local feature, if github_issue_id set then PATCH issue else POST new issue; return created/updated lists and new issue numbers (FR-001, FR-010)
- [x] T012 [US1] Implement state write-back in `src/lib/state.go` or within push service: after creating issues, write new github_issue_id per feature to config or `.roadkit.state.yaml` (FR-010)
- [x] T013 [US1] Add push error handling in `src/cli/push.go` and `src/services/push.go`: on network/auth error report clear message and exit; do not leave local or GitHub state inconsistent (FR-007)

**Checkpoint**: User Story 1 complete — push works and is independently testable

---

## Phase 4: User Story 2 - Pull Features from GitHub into Development Queue (Priority: P2)

**Goal**: Pull features from GitHub (by label, project, or both per config); add/update local queue; on conflict prompt user (keep local vs keep GitHub).

**Independent Test**: Create/update issues in GitHub with configured label or project, run `roadkit pull`, verify local queue/specs updated; create conflict (change both sides), run pull and verify prompt and resolution.

### Implementation for User Story 2

- [x] T014 [US2] Implement pull command in `src/cli/pull.go`: load config, call pull service, write results to local queue; support --dry-run
- [x] T015 [US2] Implement pull service in `src/services/pull.go`: fetch issues (and optionally project cards) per pull_source (label only, project only, or both); map to local features by issue id; add or update local queue (FR-002, FR-008)
- [x] T016 [US2] Implement conflict detection in `src/services/conflict.go`: compare local vs GitHub last-updated or content; return list of features with conflicts (FR-009)
- [x] T017 [US2] Implement conflict resolution in `src/cli/pull.go` or `src/services/conflict.go`: when conflicts exist, prompt user (keep local vs keep GitHub) and apply choice; non-interactive exit with exit code 4 and list conflicts in stdout/JSON (FR-009)
- [x] T018 [US2] Write pulled features to local queue in `src/services/pull.go` or `src/lib/queue.go`: create/update specs or config so team can use for planning (FR-002)

**Checkpoint**: User Stories 1 and 2 complete — push and pull work independently

---

## Phase 5: User Story 3 - Optional Background Sync (Daemon) (Priority: P3)

**Goal**: Optional daemon subcommand that runs push/pull on a configurable interval; graceful shutdown; rate-limit and network errors handled with retry then clear exit.

**Independent Test**: Start daemon with short interval, make a change locally or on GitHub, verify next cycle syncs; stop daemon and verify no inconsistent state; simulate rate limit and verify backoff then exit.

### Implementation for User Story 3

- [x] T019 [US3] Implement daemon subcommand in `src/cli/daemon.go`: read daemon_interval_sec from config, loop push then pull (or sync) at interval; graceful shutdown on SIGINT/SIGTERM (FR-004)
- [x] T020 [US3] In daemon loop in `src/cli/daemon.go` or `src/services/github.go`: on rate limit or network error apply retry with backoff (FR-011); after max retries exit with clear message; do not leave state inconsistent (FR-007)

**Checkpoint**: Daemon works optionally; core push/pull remain on-demand

---

## Phase 6: User Story 4 - Generate and Publish Graphical Roadmap (Priority: P4)

**Goal**: Generate human-readable roadmap (timeline or board) from feature data; publish to configured target (wiki, Pages, or committed file).

**Independent Test**: Run `roadkit roadmap publish` with config set; open published artifact in browser and verify features and status are visible (SC-004).

### Implementation for User Story 4

- [x] T021 [US4] Implement roadmap render in `src/services/roadmap.go`: build feature list from local + pulled data; output HTML or Markdown (timeline or board style) viewable in browser (FR-005)
- [x] T022 [US4] Implement roadmap publish in `src/services/roadmap.go` or `src/services/publish.go`: publish to configured target (wiki, GitHub Pages, or committed file in repo) per config (FR-005)
- [x] T023 [US4] Add roadmap subcommands in `src/cli/roadmap.go`: `roadkit roadmap generate` (write to stdout or --out path), `roadkit roadmap publish` (generate and publish); support roadmap style (timeline vs board) from config

**Checkpoint**: Roadmap generate and publish work; stakeholders can view in browser

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: CLI contract compliance, exit codes, status command, quickstart validation.

- [x] T024 [P] Add JSON output for push/pull/sync in `src/cli/push.go`, `src/cli/pull.go`: when `--output json`, emit `{"created":[],"updated":[],"conflicts":[]}` style summary (contracts/cli.md)
- [x] T025 Standardize exit codes in `src/cli/`: 0 success, 1 config/usage, 2 auth, 3 network after retries, 4 conflicts non-interactive (contracts/cli.md)
- [x] T026 Implement status (or list) command in `src/cli/status.go`: list local features and GitHub link status (issue id if present); output to stdout (contracts/cli.md)
- [x] T027 Implement sync subcommand in `src/cli/sync.go`: run push then pull (or configurable order); same flags and exit codes as push/pull
- [x] T028 Run quickstart.md flow manually and document or fix any gaps in config discovery or commands

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies — start immediately
- **Phase 2 (Foundational)**: Depends on Phase 1 — BLOCKS all user stories
- **Phase 3 (US1)**: Depends on Phase 2 — MVP
- **Phase 4 (US2)**: Depends on Phase 2; can reuse US1 push service for conflict detection
- **Phase 5 (US3)**: Depends on Phase 2; uses push/pull from US1/US2
- **Phase 6 (US4)**: Depends on Phase 2; uses feature data from discovery and optional pull
- **Phase 7 (Polish)**: Depends on Phases 3–6 for full contract compliance

### User Story Dependencies

- **US1 (Push)**: After Foundational only — no dependency on US2/US3/US4
- **US2 (Pull)**: After Foundational; conflict resolution (FR-009) independent of US1 but integrates with same config/queue
- **US3 (Daemon)**: After Foundational; invokes push/pull — best after US1+US2
- **US4 (Roadmap)**: After Foundational; reads feature data — can run after US1 or US2 for data

### Parallel Opportunities

- Phase 1: T003 [P] can run parallel to T001/T002
- Phase 2: T005 [P], T006 [P] can run in parallel; T004, T007, T008, T009 sequential or T004 then T007 parallel to T008
- After Phase 2: US1, US2, US4 can be started in parallel by different developers; US3 is best after US1+US2
- Phase 7: T024 [P], T026 can be done in parallel

---

## Parallel Example: User Story 1

```text
# After Phase 2, US1 can proceed as:
T010 (push command) → T011 (push service) → T012 (state write-back) → T013 (error handling)
```

---

## Parallel Example: User Story 2

```text
# After Phase 2, US2:
T014 (pull command) → T015 (pull service) + T016 (conflict detection) → T017 (conflict prompt) → T018 (write queue)
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup  
2. Complete Phase 2: Foundational  
3. Complete Phase 3: User Story 1 (Push)  
4. **STOP and VALIDATE**: Run push with sample config/specs; verify issues in GitHub and ID write-back  
5. Demo: `roadkit push` end-to-end

### Incremental Delivery

1. Setup + Foundational → foundation ready  
2. Add US1 (Push) → test independently → MVP  
3. Add US2 (Pull) → test independently → full sync  
4. Add US3 (Daemon) → optional convenience  
5. Add US4 (Roadmap) → publish roadmap  
6. Polish → exit codes, JSON, status, sync command

### Parallel Team Strategy

- Complete Phase 1–2 together  
- Then: Dev A = US1, Dev B = US2, Dev C = US4 (roadmap); then Dev D = US3 (daemon)  
- Polish (Phase 7) after US1–US4

---

## Notes

- [P] = different files, no dependencies on same-phase tasks  
- [USn] = task belongs to that user story for traceability  
- Each user story is independently testable per spec  
- No test tasks generated (spec does not request TDD)  
- Commit after each task or logical group  
- Config path: default `.roadkit.yaml` or `.specify/roadkit.yaml` (constitution: config as code)
