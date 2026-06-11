# studio-cli — TODO

## Phase 0 — Bootstrap
- [ ] Module scaffold, Cobra root, version cmd, CI (vet/lint/test/goreleaser snapshot)
- [ ] `internal/config` — new config file + org precedence (port from cman root.go/config.go)
- [ ] `internal/client` — REST core with org header + named-service errors
- [ ] `internal/output` — tables + `--json`
- [ ] `internal/project` — project.yaml with `type:` field (port project_config.go)
- [ ] `studio config migrate` from `~/.cman.yaml`

## Phase 1 — video commands (with studio-videos Phase 1–2)
- [ ] `internal/services/videos.go` + vendored contract fixtures
- [ ] `studio video list|get|add|update|status|assets`
- [ ] `studio video todo` + context-aware `studio todo`
- [ ] `internal/scaffold` plan/apply engine + `studio video sync --dry-run`
- [ ] `studio video import|export` (YAML/JSON/CSV via `internal/formats`)

## Phase 2 — playlist commands (with studio-playlists Phase 1–2)
- [ ] `internal/services/playlists.go` + fixtures
- [ ] `studio playlist list|get|add|items|items add (--video/--placeholder)`
- [ ] `studio playlist reorder [--from-csv]` + `refresh` with per-item report
- [ ] `studio playlist import|export|sync|todo|init`

## Phase 3 — course commands (with studio-courses Phase 1–2)
- [ ] `internal/services/courses.go` + fixtures
- [ ] `studio course list|get|add|todo`
- [ ] `studio course import` — course.yaml compatible (golden tests against monorepo example.yaml)
- [ ] `studio course export --format yaml|json|csv`
- [ ] `studio course sync` — NN_chapter/NN_lesson scaffold (port cman sync semantics)
- [ ] `studio course bulk rename|move|reorder|copy [--from-csv]` + examples/ templates
- [ ] `studio course init`

## Phase 4 — Polish & release
- [ ] Todoist passthroughs per domain
- [ ] goreleaser binaries (linux amd64/arm64, darwin arm64) + install.sh
- [ ] Shell completions; `studio init` interactive
- [ ] v1.0.0 once daily workflows fully replace cman (cutover gate in refactor MIGRATION-PLAN.md)
