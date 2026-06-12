# MEMORY — studio-cli

Durable context for agents and future sessions. Append decisions with dates; read at
session start (per AGENTS.md).

## Identity

- The unified `studio` CLI for Creator Studio — successor to the monorepo's `cman`.
- Talks to studio-courses (:5001), studio-playlists (:5002), studio-videos (:5003) via
  their published contracts only.
- Born 2026-06-11 from the `course-management` monorepo refactor (blueprint in that
  repo's `refactor/` folder).

## Decisions

- **2026-06-11 — Unified CLI over per-app CLIs.** Workflow (scaffold, import/export,
  sync, todos) is identical across domains; one config and one muscle memory for a solo
  operator; isolation preserved because the CLI is contract-only. (Refactor
  RECOMMENDATIONS.md §2 — includes the rejected alternatives.)
- **2026-06-11 — Domain command packages may not import each other**, only `internal/*` —
  keeps a future split mechanical.
- **2026-06-11 — Go shared code lives here, not in studio-shared** (single consumer).
- **2026-06-11 — `project.yaml` gains `type: course|playlist|video`** so context
  dispatch can route to the right service; cman files lacked it.
- **2026-06-11 — Scaffold consumes server-side tree exports** (`GET .../export`) instead
  of reassembling flat lists client-side like cman's sync.go did.
- **2026-06-11 — No client-side business logic, ever.** Missing server behavior is an
  app-repo issue, not a CLI workaround.

## cman parity commitments

- Aliases `task`/`tasks` for todo; dry-run UX on sync/export; CSV bulk templates in
  `examples/`; org precedence id → name → key; `init` generating template + project.yaml.
- Config migration path from `~/.cman.yaml` (one-shot `studio config migrate`).

## Operator context

- Solo developer (Jason): Go comfortable. Container-first habits, but the CLI itself is a
  local static binary (goreleaser).

## Implementation state

- **2026-06-12 — Phase 0 complete.** Go module `github.com/jasongtaylor/studio-cli`, Cobra
  root with `--org-id/--org-name/--org` global flags, `studio version`, `studio config
  get|set|list|migrate`. `internal/config` (typed Config, Save/Load, org precedence,
  cman migration), `internal/client` (org-header-injecting REST client, IsNotFound),
  `internal/output` (tabwriter tables + JSON), `internal/project` (project.yaml walk-up).
  All unit tests pass; `go vet` clean.

- **2026-06-12 — Playlist todo command added.** `studio playlist todo` mirrors video
  todos (`list`, `add`, `done`, `delete`) against the shared `/todos` API with
  `playlist_id` decoding in the typed client. Added httptest coverage for playlist
  todo client methods. `go test ./...`, `go vet ./...`, and `go build` pass.

## Gotchas / open questions

- Contract fixtures in `testdata/` must be refreshed when an app bumps `openapi.json` —
  build a refresh script early (TODO Phase 0/1).
- Binary name `studio` may collide on some systems (e.g. Sublime merge tools) — confirm
  before v1.0.0; rename is a goreleaser one-liner while pre-1.0.
