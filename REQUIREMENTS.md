# studio-cli — Requirements

## Purpose

Single command-line client for the three Creator Studio apps, owning everything local:
folder scaffolding, import/export files, project context, and day-to-day todo/status
updates from the terminal.

## Functional requirements

### Cross-cutting (all domains)
- One config: `~/.config/studio/config.yaml` — per-service API URLs, organization,
  per-domain root paths, default export format. `studio config get|set|list`.
- Org resolution precedence (carried from cman): `--organization-id` →
  `--organization-name` → `--organization` → config → `default`.
- **Project context**: a `project.yaml` in a working folder pins
  `{type: course|playlist|video, id, organization}`; context-aware commands
  (`studio sync`, `studio export`, `studio todo`) resolve the domain and ID from it —
  `cd` into a folder and work without remembering IDs.
- Dry-run (`--dry-run`) for every command that writes files or mutates the API in bulk.
- Output: human tables by default, `--json` for scripting.
- Relative paths from the APIs + local root path = absolute locations (unchanged
  contract). Numbered prefixes (`01_introduction`) applied at scaffold time.

### `studio course ...`
- `import <file.yaml|json>` — full-tree import (compatible with existing course.yaml
  shape); writes `project.yaml` on success.
- `export [id] [--format yaml|json|csv]` — full tree; CSV is the flat spreadsheet view.
- `sync [id] [--dry-run]` — scaffold `NN_chapter/NN_lesson` folders.
- `list | get | add | todo ... | bulk rename|move|reorder|copy [--from-csv]` — bulk
  shapes CSV locally, calls the JSON bulk endpoints.
- `init` — generate template course.yaml + project.yaml.

### `studio playlist ...`
- `list | get | add | todo ...`
- `items <id>` — list with position, link state, cached snapshot age.
- `items add <id> --video <video-id> | --placeholder "<title>"`
- `reorder <id> [--from-csv]` — full-order submission.
- `refresh <id>` — trigger snapshot refresh, print per-item report.
- `import | export | sync` (scaffold `playlists/<slug>/NN_video-slug` folders) | `init`.

### `studio video ...`
- `list [--status --tag] | get | add | update`
- `status <id> <stage>` — lifecycle transitions.
- `assets <id> [set <asset_type> <state>]` — asset progress.
- `todo ... | import | export | sync` (scaffold `videos/<slug>`) | `init`.

### Todos everywhere
- `studio todo list|add|done|rm` works in project context; explicit forms
  `studio course todo ...` etc. `task`/`tasks` aliases carried over from cman.

### Integrations
- `studio <domain> todoist status|sync --dry-run` passthroughs.

## Non-functional
- Static binary releases (GitHub Releases) for linux/amd64, linux/arm64, darwin/arm64;
  `install.sh` carried over from cman.
- Go unit tests for internal packages; command-level tests against httptest stubs of the
  three APIs; contract fixtures vendored from app repos.
- Helpful errors when a service is down — name the service and its configured URL.

## Out of scope
- Business logic (validation, ordering invariants, roll-ups) — the APIs own it; the CLI
  never compensates for a missing API feature by computing it locally.
- Direct DB access. API-only.
- Migration tooling (lives in studio-deploy/migration).
