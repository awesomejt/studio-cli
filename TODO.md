# studio-cli — TODO

## Phase 0 — Bootstrap
- [~] Module scaffold, Cobra root, version cmd — done; **CI workflow was never added** (no .github/workflows in repo — see 2026-07-12 follow-ups)
- [x] `internal/config` — new config file + org precedence (port from cman root.go/config.go)
- [x] `internal/client` — REST core with org header + named-service errors
- [x] `internal/output` — tables + `--json`
- [x] `internal/project` — project.yaml with `type:` field (port project_config.go)
- [x] `studio config migrate` from `~/.cman.yaml`

## Phase 1 — video commands (with studio-videos Phase 1–2)
- [x] `internal/services/videos.go` + vendored contract fixtures
- [x] `studio video list|get|add|update|status|assets`
- [x] `studio video todo` + context-aware `studio todo`
- [x] `internal/scaffold` plan/apply engine + `studio video sync --dry-run`
- [x] `studio video import|export` (YAML/JSON/CSV via `internal/formats`)

## Phase 2 — playlist commands (with studio-playlists Phase 1–2)
- [x] `internal/services/playlists.go` + fixtures
- [x] `studio playlist list|get|add|update|delete|archive`
- [x] `studio playlist items list|add (--video/--title)|delete`
- [x] `studio playlist reorder` + `refresh` with per-item report
- [x] `studio playlist import|export`
- [x] `studio playlist sync` (scaffold dirs via PlaylistEntry + ApplyPlaylists; 4 tests)
- [x] `studio playlist todo`
- [x] `studio playlist init`

## Phase 3 — course commands (with studio-courses Phase 1–2)
- [x] `internal/services/courses.go` — CoursesClient with full API surface (courses, chapters, lessons, assets, todos, import/export)
- [x] `studio course list|get|add|update|delete|archive|progress`
- [x] `studio course chapters <course-id>` + `studio course lessons <chapter-id>` + `studio course assets <lesson-id>`
- [x] `studio course todo list|add|done|delete`
- [x] `studio course import` — course.yaml compatible (single dict or list; YAML/JSON)
- [x] `studio course export --format yaml|json`
- [x] `studio course sync` — NN_chapter/NN_lesson scaffold; BuildCoursePlan + ApplyCourse in internal/scaffold; 6 tests
- [x] `studio course bulk` — copy-course, copy-chapter, update-lessons (CSV/JSON), move-lessons (--ids, --chapter)
- [x] `studio course init`

## Phase 4 — Polish & release
- [x] Todoist passthroughs per domain — `studio {course,video,playlist} todoist status|connect|disconnect|sync|reconcile`; `studio course todoist map-courses`
- [x] goreleaser binaries (linux amd64/arm64, darwin arm64) + install.sh
- [x] Shell completions (bash/zsh/fish/powershell via `studio completion`)
- [ ] v1.0.0 once daily workflows fully replace cman (cutover gate in refactor MIGRATION-PLAN.md)

## Review follow-ups (2026-06-12, see ../REPORT.md)
- [x] Command-level tests under commands/ with httptest (internal/* is tested; flag wiring is not) (2026-06-14)

## Review follow-ups (2026-07-12, see ../REPORT.md)
- [ ] Add CI workflow (vet + test + goreleaser snapshot) — Phase 0 claimed this but no .github/workflows exists
- [ ] README says "Status: planned" — stale; CLI is complete through Phase 4
- [ ] Once APIs grow pagination, thread limit/offset flags through list commands
